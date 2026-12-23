package appmodel

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/internal/skinrender"
	"plumelauncher/internal/skins"

	"github.com/egoist/mygo/ui"
)

// SkinState is the Skin & Cape dialog state (Fase 9 pulled forward).
type SkinState struct {
	Open      bool
	UUID      string
	Name      string
	Busy      string
	Error     string
	LoadError string
	Toast     string

	Appearance  *services.Appearance
	Model       string // classic | slim (upload choice)
	View        string // front | back
	Preview     *ui.Bitmap
	PreviewVer  int
	SkinModel   *skinrender.Model
	Atlas       *ui.Bitmap
	ModelVer    int
	Yaw         float32
	Pitch       float32
	Draft       bool   // preview shows a staged skin, not the profile skin
	DraftKey    string // closet key staged for the next Apply
	DraftPNG    []byte // bytes staged from a picked file; not saved until Apply
	HasDraftMdl bool   // DraftModel should be previewed instead of the profile model
	DraftModelV bool   // staged skin was chosen on the slim model
	DraftCapeID string // cape staged from the Cape tile; "" = none, "<profile>" = keep profile cape
	CapeDirty   bool   // staged cape differs from the equipped cape
	ActivePNG   []byte // active profile skin bytes, kept for backup
	BackupKey   string // closet entry created by the latest backup
	CapeImages  map[string]*ui.Bitmap
	CapePixels  map[string]*image.RGBA
	LocalImages map[string]*ui.Bitmap
	LocalVer    int
}

func (s SkinState) WriteBusy() bool { return s.Busy != "" && s.Busy != "load" }

// InitSkin creates the skin dialog signals. Call in NewApp.
func (a *App) InitSkin() {
	a.Skin = ui.NewSignalFunc(SkinState{Model: "classic", View: "front", Pitch: 0.12}, func(x, y SkinState) bool {
		return x.Open == y.Open && x.UUID == y.UUID && x.Name == y.Name && x.Busy == y.Busy &&
			x.Error == y.Error && x.LoadError == y.LoadError && x.Toast == y.Toast &&
			x.Model == y.Model && x.View == y.View && x.Draft == y.Draft && x.DraftKey == y.DraftKey && len(x.DraftPNG) == len(y.DraftPNG) && x.HasDraftMdl == y.HasDraftMdl && x.DraftModelV == y.DraftModelV && x.DraftCapeID == y.DraftCapeID && x.CapeDirty == y.CapeDirty && x.BackupKey == y.BackupKey && len(x.ActivePNG) == len(y.ActivePNG) &&
			x.PreviewVer == y.PreviewVer && x.ModelVer == y.ModelVer && x.Yaw == y.Yaw && x.Pitch == y.Pitch && x.LocalVer == y.LocalVer && (x.SkinModel == nil) == (y.SkinModel == nil) &&
			(x.Appearance == nil) == (y.Appearance == nil) &&
			len(x.CapeImages) == len(y.CapeImages) && len(x.CapePixels) == len(y.CapePixels) && len(x.LocalImages) == len(y.LocalImages)
	})
	a.SkinOpen = ui.NewSignal(false)
}

const profileCapeIDPlaceholder = "<profile>"

// equippedCapeID returns the ACTIVE cape id recorded in the profile.
func equippedCapeID(s SkinState) string {
	if s.Appearance == nil || s.Appearance.Profile == nil {
		return ""
	}
	for _, c := range s.Appearance.Profile.Capes {
		if c.State == "ACTIVE" {
			return c.ID
		}
	}
	return ""
}

// PendingChanges reports whether the staged preview differs from the
// profile (skin and/or cape), used by the dialog's Apply bar.
func (s SkinState) PendingChanges() bool { return s.hasPendingChanges() }

// PreviewCapeID returns the cape the preview is showing.
func (s SkinState) PreviewCapeID() string { return currentCapeID(s) }

// EquippedCapeID returns the cape currently worn on the profile.
func (s SkinState) EquippedCapeID() string { return equippedCapeID(s) }

// currentCapeID returns the cape the preview is showing: a staged cape if
// the user has picked one, otherwise the equipped one.
func currentCapeID(s SkinState) string {
	if s.DraftCapeID == profileCapeIDPlaceholder || (s.DraftCapeID == "" && !s.CapeDirty) {
		return equippedCapeID(s)
	}
	return s.DraftCapeID
}

func (s SkinState) PreviewCapeStaged() bool { return s.CapeDirty }

// previewCapeDirty reports whether a staged cape differs from the profile.
func (s SkinState) previewCapeDirty() bool {
	return s.CapeDirty && currentCapeID(s) != equippedCapeID(s)
}

// skinLoadErrorMessage maps profile-load failures without leaking codes.
func skinLoadErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var se *services.ServiceError
	if errors.As(err, &se) {
		if se.Code == services.ErrCodeValidation && se.Message != "" {
			return se.Message
		}
		if se.Message != "" && se.Code == services.ErrCodeNotFound {
			return se.Message
		}
	}
	return "Could not load your Minecraft profile. Check your connection and try again."
}

// skinErrorMessage maps service errors to friendly, user-facing copy.
func skinErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var se *services.ServiceError
	if errors.As(err, &se) {
		switch se.Code {
		case services.ErrCodeConflict:
			return "Minecraft is asking us to slow down a little. Wait a few seconds, then try again — your preview is unchanged."
		case services.ErrCodeValidation:
			switch {
			case strings.Contains(strings.ToLower(se.Message), "png"):
				return "That image does not look like a Minecraft skin. Try a 64×64 PNG, or an older 64×32 one."
			default:
				return "That choice could not be saved. Check the model and cape, then try again."
			}
		case services.ErrCodeCancelled:
			return "That change was cancelled."
		case services.ErrCodeNotFound:
			return "We could not find that skin. It may have been removed from your saved skins."
		}
	}
	return "Something went wrong while talking to Minecraft. Check your connection and try again."
}

// OpenSkinCape opens the editor for a Microsoft account and loads its profile.
func (a *App) OpenSkinCape(uuid, name string) {
	state := SkinState{Open: true, UUID: uuid, Name: name, Model: "classic", View: "front", Pitch: 0.12, Busy: "load", DraftCapeID: profileCapeIDPlaceholder}
	// Reopening the same account keeps the preview state from last
	// time (model choice, view angle, loaded images) instead of
	// resetting to the profile defaults. The refresh below still
	// runs, but it must not clobber a preserved choice.
	if prev := a.Skin.Peek(); prev.UUID == uuid && prev.SkinModel != nil {
		state.Model = prev.Model
		state.View = prev.View
		state.Yaw = prev.Yaw
		state.Pitch = prev.Pitch
		state.Preview = prev.Preview
		state.PreviewVer = prev.PreviewVer
		state.SkinModel = prev.SkinModel
		state.Atlas = prev.Atlas
		state.ModelVer = prev.ModelVer
		state.Appearance = prev.Appearance
		state.CapeImages = prev.CapeImages
		state.CapePixels = prev.CapePixels
		state.LocalImages = prev.LocalImages
		state.LocalVer = prev.LocalVer
		state.DraftCapeID = profileCapeIDPlaceholder
		state.CapeDirty = false
		state.Busy = ""
	}
	a.Skin.Set(state)
	a.SkinOpen.Set(true)
	if a.Skins == nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Busy = ""
			s.LoadError = "Unable to load your Minecraft profile."
			return s
		})
		return
	}
	go func() {
		local, _ := a.Skins.ListLocalSkins()
		appearance, err := a.Skins.GetProfileAppearance(uuid)
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				if s.UUID != uuid {
					return s
				}
				if err != nil {
					s.Busy = ""
					s.LoadError = skinLoadErrorMessage(err)
					if local != nil {
						s.Appearance = &services.Appearance{LocalSkins: local}
					}
					return s
				}
				s.Appearance = appearance
				s.applyCape()
				// Only adopt the profile variant on first load; a
				// preserved preview choice (same account reopened)
				// already has a model and must win.
				if s.SkinModel == nil {
					if skin := appearance.Profile.ActiveSkin(); skin != nil {
						s.Model = strings.ToLower(skin.Variant)
						if s.Model != "slim" {
							s.Model = "classic"
						}
					}
				} else {
					s.Busy = ""
				}
				return s
			})
			if err == nil {
				a.loadSkinPreview(uuid)
				a.loadCapeImages(appearance)
				a.loadLocalImages(local)
			} else if local != nil {
				a.loadLocalImages(local)
			}
		})
	}()
}

// CloseSkinCape closes the editor without applying a staged preview.
func (a *App) CloseSkinCape() {
	a.Skin.Update(func(s SkinState) SkinState {
		s.Open = false
		s.Draft = false
		s.DraftKey = ""
		s.DraftPNG = nil
		s.HasDraftMdl = false
		s.DraftModelV = false
		s.DraftCapeID = profileCapeIDPlaceholder
		s.CapeDirty = false
		s.Error = ""
		return s
	})
	a.SkinOpen.Set(false)
}

// SetSkinModel / SetSkinView switch the editor choices.
func (a *App) SetSkinModel(v string) {
	a.Skin.Update(func(s SkinState) SkinState {
		s.Model = v
		if s.SkinModel != nil {
			// Rebuild the geometry from the normalized atlas so the
			// preview arm width follows the choice immediately, not
			// only on the next upload. The atlas is already 64x128
			// with mirrored limbs, so re-running NewModel is safe.
			s.SkinModel = skinrender.NewModel(s.SkinModel.Skin, v == "slim")
			s.applyCape()
		}
		return s
	})
}

func (s *SkinState) applyCape() {
	if s.SkinModel == nil {
		return
	}
	id := currentCapeID(*s)
	if id == "" && !s.CapeDirty {
		id = equippedCapeID(*s)
	}
	var cape *image.RGBA
	if id != "" {
		cape = s.CapePixels[id]
	}
	if cape == nil {
		s.SkinModel.Cape = nil
	} else {
		s.SkinModel.SetCape(cape)
	}
	s.Atlas = ui.NewBitmap(s.SkinModel.Atlas128())
	s.ModelVer++
}
func (a *App) SetSkinView(v string) {
	a.Skin.Update(func(s SkinState) SkinState {
		s.View = v
		if v == "back" {
			s.Yaw = math.Pi
		} else {
			s.Yaw = 0
		}
		return s
	})
}

// SetSkinYawPitch rotates the 3D preview; pitch is clamped like the
// reference preview so the model cannot flip over the poles.
func (a *App) SetSkinYawPitch(yaw, pitch float32) {
	a.Skin.Update(func(s SkinState) SkinState {
		s.Yaw = yaw
		s.Pitch = clampSkinPitch(pitch)
		return s
	})
}

func clampSkinPitch(v float32) float32 {
	if v < -0.9 {
		return -0.9
	}
	if v > 0.9 {
		return 0.9
	}
	return v
}

func decodeSkinRGBA(data []byte) *image.RGBA {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return rgba
}

func skinModelFor(rgba *image.RGBA, slim bool) (*skinrender.Model, *ui.Bitmap) {
	if rgba == nil {
		return nil, nil
	}
	model := skinrender.NewModel(rgba, slim)
	return model, ui.NewBitmap(model.Atlas128())
}

func (a *App) finishSkinLoad(uuid string) {
	a.post(func() {
		a.Skin.Update(func(s SkinState) SkinState {
			if s.UUID == uuid && s.Busy == "load" {
				s.Busy = ""
			}
			return s
		})
	})
}

func (a *App) loadSkinPreview(uuid string) {
	go func() {
		if a.Accounts == nil {
			a.finishSkinLoad(uuid)
			return
		}
		dataURL, err := a.Accounts.GetAccountSkin(uuid)
		if err != nil || dataURL == "" {
			a.finishSkinLoad(uuid)
			return
		}
		png, derr := decodeSkinDataURL(dataURL)
		if derr != nil || len(png) == 0 {
			a.finishSkinLoad(uuid)
			return
		}
		bmp, derr := ui.DecodeBitmap(png)
		if derr != nil {
			a.finishSkinLoad(uuid)
			return
		}
		rgba := decodeSkinRGBA(png)
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				if s.UUID != uuid {
					return s
				}
				if s.Draft {
					if s.Busy == "load" {
						s.Busy = ""
					}
					return s
				}
				s.Preview = bmp.Pixelated()
				s.PreviewVer++
				s.ActivePNG = append([]byte(nil), png...)
				if rgba != nil {
					slim := skinrender.DetectSlim(rgba)
					if s.SkinModel != nil {
						slim = s.Model == "slim"
					}
					s.SkinModel, _ = skinModelFor(rgba, slim)
					s.applyCape()
				}
				if s.Busy == "load" {
					s.Busy = ""
				}
				return s
			})
		})
	}()
}

func (a *App) loadCapeImages(appearance *services.Appearance) {
	if appearance == nil || appearance.Profile == nil {
		return
	}
	for _, cape := range appearance.Profile.Capes {
		id, url := cape.ID, cape.URL
		go func() {
			data := fetchImageBytes(url)
			if data == nil {
				return
			}
			bmp, err := ui.DecodeBitmap(data)
			if err != nil {
				return
			}
			rgba := decodeSkinRGBA(data)
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState {
					if s.CapeImages == nil {
						s.CapeImages = map[string]*ui.Bitmap{}
					}
					s.CapeImages[id] = bmp.Pixelated()
					if rgba != nil {
						if s.CapePixels == nil {
							s.CapePixels = map[string]*image.RGBA{}
						}
						s.CapePixels[id] = rgba
					}
					s.applyCape()
					return s
				})
			})
		}()
	}
}

func (a *App) loadLocalImages(list []services.ClosetSkin) {
	if a.Skins == nil {
		return
	}
	for _, entry := range list {
		key := entry.TextureKey
		go func() {
			png, err := a.Skins.LoadLocalSkinPNG(key)
			if err != nil || len(png) == 0 {
				return
			}
			bmp, derr := ui.DecodeBitmap(png)
			if derr != nil {
				return
			}
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState {
					if s.LocalImages == nil {
						s.LocalImages = map[string]*ui.Bitmap{}
					}
					s.LocalImages[key] = bmp.Pixelated()
					s.LocalVer++
					return s
				})
			})
		}()
	}
}

func fetchImageBytes(url string) []byte {
	if url == "" {
		return nil
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || len(data) == 0 {
		return nil
	}
	return data
}

func (a *App) skinWrite(label string, action func() (*services.Appearance, error)) {
	if a.Skins == nil {
		return
	}
	uuid := a.Skin.Peek().UUID
	a.Skin.Update(func(s SkinState) SkinState { s.Busy = label; s.Error = ""; return s })
	go func() {
		appearance, err := action()
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Busy = ""
				if err != nil {
					s.Error = skinErrorMessage(err)
					// Keep a staged skin preview after a rejected write so
					// the user can retry once Minecraft allows it again.
					return s
				}
				s.Appearance = appearance
				s.DraftCapeID = profileCapeIDPlaceholder
				s.CapeDirty = false
				if label != "cape" {
					s.Draft = false
					s.DraftKey = ""
					s.DraftPNG = nil
					s.HasDraftMdl = false
					s.DraftModelV = false
					if appearance != nil && appearance.Profile.ActiveSkin() != nil {
						s.Model = strings.ToLower(appearance.Profile.ActiveSkin().Variant)
						if s.Model != "slim" {
							s.Model = "classic"
						}
					}
				}
				s.applyCape()
				switch label {
				case "reset":
					s.Toast = "Back to the default skin."
				case "apply":
					s.Toast = "Looking good — your new look is live."
				default:
					s.Toast = "Saved."
				}
				return s
			})
			if err == nil {
				a.loadSkinPreview(uuid)
				a.loadSkins()
				if appearance != nil {
					a.loadCapeImages(appearance)
				}
				a.afterDelay(2*time.Second, func() {
					a.Skin.Update(func(s SkinState) SkinState { s.Toast = ""; return s })
				})
			}
		})
	}()
}

// UploadSkinFile stages a picked PNG as the draft preview and saves it to
// the closet. The profile is not touched until ApplyDraftSkin.
func (a *App) UploadSkinFile(path string) {
	if a.Skins == nil {
		return
	}
	if !strings.HasSuffix(strings.ToLower(path), ".png") {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "Choose a PNG skin file to preview."; return s })
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "We could not read that file. Choose it again, or pick a different one."
			return s
		})
		return
	}
	if info.Size() > 1<<20 {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "That image is too large for a skin. Skin PNGs are usually only a few kilobytes — try exporting it again."
			return s
		})
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 1<<20 {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "We could not read that file. Choose it again, or pick a different one."
			return s
		})
		return
	}
	normalized, err := skins.Normalize(data)
	if err != nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "That image does not look like a Minecraft skin. Try a 64×64 PNG, or an older 64×32 one."
			return s
		})
		return
	}
	a.stageSkin("upload", normalized)
}

// stageSkin shows normalized PNG bytes as the draft preview only. It
// writes nothing to the closet and nothing to Mojang; saving happens on
// Apply, and the previous skin is backed up first.
func (a *App) stageSkin(label string, normalized []byte) {
	slim := a.Skin.Peek().Model == "slim"
	a.Skin.Update(func(s SkinState) SkinState { s.Busy = label; s.Error = ""; return s })
	go func() {
		bmp, err := ui.DecodeBitmap(normalized)
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Busy = ""
				if err != nil || bmp == nil {
					s.Error = "That image could not be read. Try a different PNG file."
					return s
				}
				s.Preview = bmp.Pixelated()
				s.PreviewVer++
				s.HasDraftMdl = true
				s.DraftModelV = slim
				if rgba := decodeSkinRGBA(normalized); rgba != nil {
					s.SkinModel, _ = skinModelFor(rgba, slim)
					s.applyCape()
				}
				s.Draft = true
				s.DraftKey = ""
				s.DraftPNG = append([]byte(nil), normalized...)
				s.Toast = ""
				return s
			})
		})
	}()
}

// PreviewLocalSkin shows a saved closet skin as the draft preview, with its
// saved model. Nothing is written to Mojang or back to the closet.
func (a *App) PreviewLocalSkin(entry services.ClosetSkin) {
	if a.Skins == nil {
		return
	}
	key := entry.TextureKey
	variant := "classic"
	if entry.Variant == "slim" {
		variant = "slim"
	}
	a.Skin.Update(func(s SkinState) SkinState { s.Busy = "preview"; s.Error = ""; return s })
	go func() {
		pngData, err := a.Skins.LoadLocalSkinPNG(key)
		if err != nil || len(pngData) == 0 {
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState {
					s.Busy = ""
					s.Error = "That saved skin could not be opened. Try another one."
					return s
				})
			})
			return
		}
		bmp, derr := ui.DecodeBitmap(pngData)
		if derr != nil {
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState {
					s.Busy = ""
					s.Error = "That saved skin could not be opened. Try another one."
					return s
				})
			})
			return
		}
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Busy = ""
				s.Model = variant
				s.Preview = bmp.Pixelated()
				s.PreviewVer++
				s.HasDraftMdl = true
				s.DraftModelV = variant == "slim"
				if rgba := decodeSkinRGBA(pngData); rgba != nil {
					s.SkinModel, _ = skinModelFor(rgba, variant == "slim")
					s.applyCape()
				}
				s.Draft = true
				s.DraftKey = key
				s.DraftPNG = nil
				s.Error = ""
				return s
			})
		})
	}()
}

// PreviewCape stages a cape on the 3D figure only. Nothing is equipped on
// the profile until ApplyDraftSkin.
func (a *App) PreviewCape(capeID string) {
	a.Skin.Update(func(s SkinState) SkinState {
		s.DraftCapeID = capeID
		s.CapeDirty = true
		s.Error = ""
		s.applyCape()
		s.ModelVer++
		return s
	})
}

// PreviewNoCape stages hiding the cape on the figure only.
func (a *App) PreviewNoCape() { a.PreviewCape("") }

// DiscardSkinDraft drops a staged preview and restores the profile skin.
func (a *App) DiscardSkinDraft() {
	uuid := a.Skin.Peek().UUID
	a.Skin.Update(func(s SkinState) SkinState {
		s.Draft = false
		s.DraftKey = ""
		s.DraftPNG = nil
		s.HasDraftMdl = false
		s.DraftModelV = false
		s.DraftCapeID = profileCapeIDPlaceholder
		s.CapeDirty = false
		s.Error = ""
		if len(s.ActivePNG) > 0 {
			if bmp, err := ui.DecodeBitmap(s.ActivePNG); err == nil {
				s.Preview = bmp.Pixelated()
				s.PreviewVer++
			}
			if rgba := decodeSkinRGBA(s.ActivePNG); rgba != nil {
				s.SkinModel, _ = skinModelFor(rgba, s.Model == "slim")
				s.applyCape()
			}
		}
		return s
	})
	a.loadSkinPreview(uuid)
}

// hasPendingChanges reports whether the staged preview differs from the
// profile skin already applied.
func (s SkinState) hasPendingChanges() bool {
	return s.Draft || s.previewCapeDirty()
}

// ApplyDraftSkin saves the staged skin once, backs up the previous active
// skin, then writes skin and cape through the existing service API.
func (a *App) ApplyDraftSkin() {
	if a.Skins == nil {
		return
	}
	st := a.Skin.Peek()
	if !st.hasPendingChanges() {
		return
	}
	// Resolve staged skin bytes first; saving is idempotent by content,
	// so re-applying the same skin never creates a second entry.
	var pngData []byte
	var skinVariant skins.SkinVariant
	haveSkin := st.Draft && (len(st.DraftPNG) > 0 || st.DraftKey != "")
	if haveSkin {
		if len(st.DraftPNG) > 0 {
			pngData = append([]byte(nil), st.DraftPNG...)
		} else {
			loaded, err := a.Skins.LoadLocalSkinPNG(st.DraftKey)
			if err != nil || len(loaded) == 0 {
				a.Skin.Update(func(s SkinState) SkinState {
					s.Error = "That skin could not be opened. Choose it again, then apply."
					return s
				})
				return
			}
			pngData = loaded
		}
		skinVariant = skins.VariantClassic
		if st.Model == "slim" {
			skinVariant = skins.VariantSlim
		}
	}
	if haveSkin {
		if err := a.backupActiveSkin(); err != nil {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Error = "Your current skin could not be backed up, so nothing was changed. Try again."
				return s
			})
			return
		}
		if _, err := a.Skins.SaveLocalSkin(pngData, skinVariant); err != nil {
			a.Skin.Update(func(s SkinState) SkinState { s.Error = "That skin could not be saved yet. Try again."; return s })
			return
		}
	}
	capeTodo := st.previewCapeDirty()
	capeID := currentCapeID(st)
	uuid := st.UUID
	variant := skinVariant
	a.skinWrite("apply", func() (*services.Appearance, error) {
		var appearance *services.Appearance
		var err error
		if haveSkin {
			appearance, err = a.Skins.UploadSkin(uuid, pngData, variant)
			if err != nil {
				return nil, err
			}
		}
		if capeTodo {
			if capeID == "" {
				appearance, err = a.Skins.HideCape(uuid)
			} else {
				appearance, err = a.Skins.EquipCape(uuid, capeID)
			}
			if err != nil {
				// Skin may already be live while the cape could not be
				// applied; keep the staged cape so the user can retry.
				a.post(func() {
					a.Skin.Update(func(s SkinState) SkinState {
						s.DraftCapeID = capeID
						s.CapeDirty = true
						s.applyCape()
						return s
					})
				})
				return appearance, err
			}
		}
		return appearance, nil
	})
}

// BackupSkin saves the active profile skin into the closet, once.
func (a *App) BackupSkin() {
	if a.Skins == nil {
		return
	}
	if !a.Skin.Peek().hasActiveCustomSkin() {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "There is no custom skin to back up yet."; return s })
		return
	}
	if err := a.backupActiveSkin(); err != nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "Your current skin could not be backed up. Try again."
			return s
		})
		return
	}
	a.Skin.Update(func(s SkinState) SkinState { s.Toast = "Current skin backed up."; return s })
	a.afterDelay(2*time.Second, func() {
		a.Skin.Update(func(s SkinState) SkinState {
			if s.Toast == "Current skin backed up." {
				s.Toast = ""
			}
			return s
		})
	})
}

func (s SkinState) hasActiveCustomSkin() bool {
	if s.Appearance == nil || s.Appearance.Profile == nil || s.Appearance.Profile.ActiveSkin() == nil {
		return false
	}
	return len(s.ActivePNG) > 0
}

// backupActiveSkin stores the active custom skin in the closet. Default
// Steve (no custom profile skin) is never backed up.
func (a *App) backupActiveSkin() error {
	if a.Skins == nil {
		return nil
	}
	st := a.Skin.Peek()
	if !st.hasActiveCustomSkin() {
		return nil
	}
	variant := skins.VariantClassic
	if strings.EqualFold(st.Appearance.Profile.ActiveSkin().Variant, "SLIM") {
		variant = skins.VariantSlim
	}
	key, err := a.Skins.SaveLocalSkin(st.ActivePNG, variant)
	if err != nil {
		return err
	}
	list, _ := a.Skins.ListLocalSkins()
	a.Skin.Update(func(s SkinState) SkinState {
		if s.Appearance == nil {
			s.Appearance = &services.Appearance{}
		}
		if list != nil {
			s.Appearance.LocalSkins = list
		}
		s.BackupKey = key
		return s
	})
	if list != nil {
		a.loadLocalImages(list)
	}
	return nil
}

// EquipCapeNF previews a cape on the figure only; it equips on Apply.
func (a *App) EquipCapeNF(capeID string) { a.PreviewCape(capeID) }

// HideCapeNF previews no cape on the figure only; it hides on Apply.
func (a *App) HideCapeNF() { a.PreviewNoCape() }

// ResetSkinNF backs up the active skin, then restores the default look.
func (a *App) ResetSkinNF() {
	if err := a.backupActiveSkin(); err != nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "Your current skin could not be backed up, so nothing was changed. Try again."
			return s
		})
		return
	}
	a.Skin.Update(func(s SkinState) SkinState {
		s.Draft = false
		s.DraftKey = ""
		s.DraftPNG = nil
		s.HasDraftMdl = false
		s.DraftModelV = false
		return s
	})
	uuid := a.Skin.Peek().UUID
	a.skinWrite("reset", func() (*services.Appearance, error) {
		return a.Skins.ResetSkin(uuid)
	})
}

// DeleteLocalSkin removes a closet entry and refreshes the list.
func (a *App) DeleteLocalSkin(key string) {
	if a.Skins == nil {
		return
	}
	go func() {
		err := a.Skins.DeleteLocalSkin(key)
		list, lerr := a.Skins.ListLocalSkins()
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				if err != nil {
					s.Error = "That saved skin could not be removed. Try again."
					return s
				}
				if s.DraftKey == key {
					s.DraftKey = ""
				}
				if lerr == nil && s.Appearance != nil {
					s.Appearance.LocalSkins = list
				} else if lerr == nil {
					s.Appearance = &services.Appearance{LocalSkins: list}
				}
				delete(s.LocalImages, key)
				s.LocalVer++
				return s
			})
		})
	}()
}
