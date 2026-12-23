package appmodel

import (
	"bytes"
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
			x.Model == y.Model && x.View == y.View && x.Draft == y.Draft && x.DraftKey == y.DraftKey && x.BackupKey == y.BackupKey && len(x.ActivePNG) == len(y.ActivePNG) &&
			x.PreviewVer == y.PreviewVer && x.ModelVer == y.ModelVer && x.Yaw == y.Yaw && x.Pitch == y.Pitch && x.LocalVer == y.LocalVer && (x.SkinModel == nil) == (y.SkinModel == nil) &&
			(x.Appearance == nil) == (y.Appearance == nil) &&
			len(x.CapeImages) == len(y.CapeImages) && len(x.CapePixels) == len(y.CapePixels) && len(x.LocalImages) == len(y.LocalImages)
	})
	a.SkinOpen = ui.NewSignal(false)
}

// OpenSkinCape opens the editor for a Microsoft account and loads its profile.
func (a *App) OpenSkinCape(uuid, name string) {
	state := SkinState{Open: true, UUID: uuid, Name: name, Model: "classic", View: "front", Pitch: 0.12, Busy: "load"}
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
				s.Busy = ""
				if err != nil {
					s.LoadError = err.Error()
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

// CloseSkinCape closes the editor.
func (a *App) CloseSkinCape() {
	a.Skin.Update(func(s SkinState) SkinState {
		s.Open = false
		s.Draft = false
		s.DraftKey = ""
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
	var cape *image.RGBA
	if s.Appearance != nil && s.Appearance.Profile != nil {
		for _, c := range s.Appearance.Profile.Capes {
			if c.State == "ACTIVE" {
				cape = s.CapePixels[c.ID]
				break
			}
		}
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

func (a *App) loadSkinPreview(uuid string) {
	if a.Accounts == nil {
		return
	}
	dataURL, err := a.Accounts.GetAccountSkin(uuid)
	if err != nil || dataURL == "" {
		return
	}
	png, derr := decodeSkinDataURL(dataURL)
	if derr != nil || len(png) == 0 {
		return
	}
	bmp, derr := ui.DecodeBitmap(png)
	if derr != nil {
		return
	}
	a.post(func() {
		a.Skin.Update(func(s SkinState) SkinState {
			if s.UUID != uuid || s.Draft {
				return s
			}
			s.Preview = bmp.Pixelated()
			s.PreviewVer++
			s.ActivePNG = append([]byte(nil), png...)
			if rgba := decodeSkinRGBA(png); rgba != nil {
				slim := skinrender.DetectSlim(rgba)
				if s.SkinModel != nil {
					slim = s.Model == "slim"
				}
				s.SkinModel, _ = skinModelFor(rgba, slim)
				s.applyCape()
			}
			return s
		})
	})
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
					s.Error = err.Error()
					return s
				}
				s.Appearance = appearance
				// A cape change must not wipe a staged skin preview.
				if label != "cape" {
					s.Draft = false
					s.DraftKey = ""
					if appearance != nil {
						if skin := appearance.Profile.ActiveSkin(); skin != nil {
							s.Model = strings.ToLower(skin.Variant)
							if s.Model != "slim" {
								s.Model = "classic"
							}
						}
					}
				}
				s.applyCape()
				s.Toast = "Saved"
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
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "Pick a PNG file."; return s })
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "That file could not be read."; return s })
		return
	}
	if info.Size() > 1<<20 {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "That PNG is too large. Skin files are small; re-export the image."
			return s
		})
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 1<<20 {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "That file could not be read."; return s })
		return
	}
	normalized, err := skins.Normalize(data)
	if err != nil {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "That PNG is not a valid Minecraft skin. Use 64x64 or legacy 64x32."
			return s
		})
		return
	}
	a.stageSkin("upload", normalized)
}

// stageSkin saves normalized PNG bytes to the closet and shows them as the
// draft preview without writing to Mojang.
func (a *App) stageSkin(label string, normalized []byte) {
	variant := skins.VariantClassic
	slim := a.Skin.Peek().Model == "slim"
	if slim {
		variant = skins.VariantSlim
	}
	a.Skin.Update(func(s SkinState) SkinState { s.Busy = label; s.Error = ""; return s })
	go func() {
		key, err := a.Skins.SaveLocalSkin(normalized, variant)
		list, _ := a.Skins.ListLocalSkins()
		bmp, _ := ui.DecodeBitmap(normalized)
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Busy = ""
				if err != nil {
					s.Error = "Unable to save that skin to your saved skins."
					return s
				}
				if s.Appearance == nil {
					s.Appearance = &services.Appearance{}
				}
				s.Appearance.LocalSkins = list
				if bmp != nil {
					s.Preview = bmp.Pixelated()
					s.PreviewVer++
				}
				if rgba := decodeSkinRGBA(normalized); rgba != nil {
					s.SkinModel, _ = skinModelFor(rgba, s.Model == "slim")
					s.applyCape()
				}
				s.Draft = true
				s.DraftKey = key
				s.Toast = "Saved to your skins."
				return s
			})
			if list != nil {
				a.loadLocalImages(list)
			}
			a.afterDelay(2*time.Second, func() {
				a.Skin.Update(func(s SkinState) SkinState {
					if s.Toast == "Saved to your skins." {
						s.Toast = ""
					}
					return s
				})
			})
		})
	}()
}

// PreviewLocalSkin stages a saved closet skin as the draft preview without
// uploading it.
func (a *App) PreviewLocalSkin(entry services.ClosetSkin) {
	if a.Skins == nil {
		return
	}
	key := entry.TextureKey
	variant := "classic"
	if entry.Variant == "slim" {
		variant = "slim"
	}
	go func() {
		png, err := a.Skins.LoadLocalSkinPNG(key)
		if err != nil || len(png) == 0 {
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState { s.Error = "Unable to load that skin."; return s })
			})
			return
		}
		bmp, derr := ui.DecodeBitmap(png)
		if derr != nil {
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState { s.Error = "Unable to load that skin."; return s })
			})
			return
		}
		a.post(func() {
			a.Skin.Update(func(s SkinState) SkinState {
				s.Model = variant
				s.Preview = bmp.Pixelated()
				s.PreviewVer++
				if rgba := decodeSkinRGBA(png); rgba != nil {
					s.SkinModel, _ = skinModelFor(rgba, variant == "slim")
					s.applyCape()
				}
				s.Draft = true
				s.DraftKey = key
				s.Error = ""
				return s
			})
		})
	}()
}

// DiscardSkinDraft drops a staged preview and restores the profile skin.
func (a *App) DiscardSkinDraft() {
	uuid := a.Skin.Peek().UUID
	a.Skin.Update(func(s SkinState) SkinState {
		s.Draft = false
		s.DraftKey = ""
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

// ApplyDraftSkin backs up the active profile skin, then uploads the staged
// closet skin with the chosen model.
func (a *App) ApplyDraftSkin() {
	if a.Skins == nil {
		return
	}
	st := a.Skin.Peek()
	if !st.Draft || st.DraftKey == "" {
		return
	}
	key := st.DraftKey
	variant := skins.VariantClassic
	if st.Model == "slim" {
		variant = skins.VariantSlim
	}
	if err := a.backupActiveSkin(); err != nil {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = err.Error(); return s })
		return
	}
	uuid := st.UUID
	a.skinWrite("apply", func() (*services.Appearance, error) {
		png, err := a.Skins.LoadLocalSkinPNG(key)
		if err != nil {
			return nil, err
		}
		return a.Skins.UploadSkin(uuid, png, variant)
	})
}

// BackupSkin saves the active profile skin into the closet.
func (a *App) BackupSkin() {
	if a.Skins == nil {
		return
	}
	if err := a.backupActiveSkin(); err != nil {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = err.Error(); return s })
		return
	}
	list, _ := a.Skins.ListLocalSkins()
	a.Skin.Update(func(s SkinState) SkinState {
		if s.Appearance == nil {
			s.Appearance = &services.Appearance{}
		}
		s.Appearance.LocalSkins = list
		s.Toast = "Active skin backed up to Saved Skins."
		return s
	})
	if list != nil {
		a.loadLocalImages(list)
	}
	a.afterDelay(2*time.Second, func() {
		a.Skin.Update(func(s SkinState) SkinState {
			if s.Toast == "Active skin backed up to Saved Skins." {
				s.Toast = ""
			}
			return s
		})
	})
}

// backupActiveSkin stores the active custom skin in the closet. Default
// Steve (no custom profile skin) is never backed up.
func (a *App) backupActiveSkin() error {
	if a.Skins == nil {
		return nil
	}
	st := a.Skin.Peek()
	if st.Appearance == nil || st.Appearance.Profile == nil || st.Appearance.Profile.ActiveSkin() == nil {
		return nil
	}
	if len(st.ActivePNG) == 0 {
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

// ResetSkinNF restores the default skin.
func (a *App) ResetSkinNF() {
	if err := a.backupActiveSkin(); err != nil {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = err.Error(); return s })
		return
	}
	uuid := a.Skin.Peek().UUID
	a.skinWrite("reset", func() (*services.Appearance, error) {
		return a.Skins.ResetSkin(uuid)
	})
}

// EquipCapeNF equips a cape by id.
func (a *App) EquipCapeNF(capeID string) {
	uuid := a.Skin.Peek().UUID
	a.skinWrite("cape", func() (*services.Appearance, error) {
		return a.Skins.EquipCape(uuid, capeID)
	})
}

// HideCapeNF hides the equipped cape.
func (a *App) HideCapeNF() {
	uuid := a.Skin.Peek().UUID
	a.skinWrite("cape", func() (*services.Appearance, error) {
		return a.Skins.HideCape(uuid)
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
					s.Error = "Unable to delete that skin."
					return s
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
