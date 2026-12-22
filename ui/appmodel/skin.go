package appmodel

import (
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"plumelauncher/internal/services"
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
	Draft       bool // preview shows a just-picked file, not the profile skin
	CapeImages  map[string]*ui.Bitmap
	LocalImages map[string]*ui.Bitmap
	LocalVer    int
}

func (s SkinState) WriteBusy() bool { return s.Busy != "" && s.Busy != "load" }

// InitSkin creates the skin dialog signals. Call in NewApp.
func (a *App) InitSkin() {
	a.Skin = ui.NewSignalFunc(SkinState{Model: "classic", View: "front"}, func(x, y SkinState) bool {
		return x.Open == y.Open && x.UUID == y.UUID && x.Name == y.Name && x.Busy == y.Busy &&
			x.Error == y.Error && x.LoadError == y.LoadError && x.Toast == y.Toast &&
			x.Model == y.Model && x.View == y.View && x.Draft == y.Draft &&
			x.PreviewVer == y.PreviewVer && x.LocalVer == y.LocalVer &&
			(x.Appearance == nil) == (y.Appearance == nil) &&
			len(x.CapeImages) == len(y.CapeImages) && len(x.LocalImages) == len(y.LocalImages)
	})
	a.SkinOpen = ui.NewSignal(false)
}

// OpenSkinCape opens the editor for a Microsoft account and loads its profile.
func (a *App) OpenSkinCape(uuid, name string) {
	a.Skin.Set(SkinState{Open: true, UUID: uuid, Name: name, Model: "classic", View: "front", Busy: "load"})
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
				if skin := appearance.Profile.ActiveSkin(); skin != nil {
					s.Model = strings.ToLower(skin.Variant)
					if s.Model != "slim" {
						s.Model = "classic"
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
	a.Skin.Update(func(s SkinState) SkinState { s.Model = v; return s })
}
func (a *App) SetSkinView(v string) {
	a.Skin.Update(func(s SkinState) SkinState { s.View = v; return s })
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
		a.Skin.Update(func(s SkinState) SkinState {
			s.Preview = bmp.Pixelated()
			s.PreviewVer++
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
