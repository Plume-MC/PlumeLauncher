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
	Draft       bool // preview shows a just-picked file, not the profile skin
	CapeImages  map[string]*ui.Bitmap
	LocalImages map[string]*ui.Bitmap
	LocalVer    int
}

func (s SkinState) WriteBusy() bool { return s.Busy != "" && s.Busy != "load" }

// InitSkin creates the skin dialog signals. Call in NewApp.
func (a *App) InitSkin() {
	a.Skin = ui.NewSignalFunc(SkinState{Model: "classic", View: "front", Pitch: 0.12}, func(x, y SkinState) bool {
		return x.Open == y.Open && x.UUID == y.UUID && x.Name == y.Name && x.Busy == y.Busy &&
			x.Error == y.Error && x.LoadError == y.LoadError && x.Toast == y.Toast &&
			x.Model == y.Model && x.View == y.View && x.Draft == y.Draft &&
			x.PreviewVer == y.PreviewVer && x.ModelVer == y.ModelVer && x.Yaw == y.Yaw && x.Pitch == y.Pitch && x.LocalVer == y.LocalVer && (x.SkinModel == nil) == (y.SkinModel == nil) &&
			(x.Appearance == nil) == (y.Appearance == nil) &&
			len(x.CapeImages) == len(y.CapeImages) && len(x.LocalImages) == len(y.LocalImages)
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
	a.Skin.Update(func(s SkinState) SkinState { s.Open = false; return s })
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
			s.Atlas = ui.NewBitmap(s.SkinModel.Skin)
			s.ModelVer++
		}
		return s
	})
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
	return model, ui.NewBitmap(model.Skin)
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
			if rgba := decodeSkinRGBA(png); rgba != nil {
				slim := skinrender.DetectSlim(rgba)
				if s.SkinModel != nil {
					slim = s.Model == "slim"
				}
				s.SkinModel, s.Atlas = skinModelFor(rgba, slim)
				s.ModelVer++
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
			bmp := fetchBitmap(url)
			if bmp == nil {
				return
			}
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState {
					if s.CapeImages == nil {
						s.CapeImages = map[string]*ui.Bitmap{}
					}
					s.CapeImages[id] = bmp.Pixelated()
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

func fetchBitmap(url string) *ui.Bitmap {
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
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return bmp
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
				s.Draft = false
				s.Appearance = appearance
				if appearance != nil {
					if skin := appearance.Profile.ActiveSkin(); skin != nil {
						s.Model = strings.ToLower(skin.Variant)
						if s.Model != "slim" {
							s.Model = "classic"
						}
					}
				}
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

// UploadSkinFile uploads a PNG file picked in the dialog.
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
	if err != nil {
		a.Skin.Update(func(s SkinState) SkinState { s.Error = "That file could not be read."; return s })
		return
	}
	if len(data) > 1<<20 {
		a.Skin.Update(func(s SkinState) SkinState {
			s.Error = "That PNG is too large. Skin files are small; re-export the image."
			return s
		})
		return
	}
	// Draft preview until the profile responds.
	if bmp, derr := ui.DecodeBitmap(data); derr == nil {
		slim := a.Skin.Peek().Model == "slim"
		a.Skin.Update(func(s SkinState) SkinState {
			s.Preview = bmp.Pixelated()
			s.PreviewVer++
			if rgba := decodeSkinRGBA(data); rgba != nil {
				s.SkinModel, s.Atlas = skinModelFor(rgba, slim)
				s.ModelVer++
			}
			s.Draft = true
			return s
		})
	}
	variant := skins.VariantClassic
	if a.Skin.Peek().Model == "slim" {
		variant = skins.VariantSlim
	}
	uuid := a.Skin.Peek().UUID
	a.skinWrite("upload", func() (*services.Appearance, error) {
		return a.Skins.UploadSkin(uuid, data, variant)
	})
}

// ResetSkinNF restores the default skin.
func (a *App) ResetSkinNF() {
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

// ApplyLocalSkin uploads a closet skin to the profile.
func (a *App) ApplyLocalSkin(entry services.ClosetSkin) {
	if a.Skins == nil {
		return
	}
	uuid := a.Skin.Peek().UUID
	go func() {
		png, err := a.Skins.LoadLocalSkinPNG(entry.TextureKey)
		if err != nil {
			a.post(func() {
				a.Skin.Update(func(s SkinState) SkinState { s.Error = "Unable to load that skin."; return s })
			})
			return
		}
		variant := skins.VariantClassic
		if entry.Variant == "slim" {
			variant = skins.VariantSlim
		}
		a.skinWrite("upload", func() (*services.Appearance, error) {
			return a.Skins.UploadSkin(uuid, png, variant)
		})
	}()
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
