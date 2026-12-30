package appmodel

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"

	"plumelauncher/internal/content"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
	// Modrinth serves most project icons as WebP; register the decoder
	// so ui.DecodeBitmap can decode them.
	_ "golang.org/x/image/webp"
)

// Sort identifiers for Modrinth search.
const (
	ModrinthSortRelevance = "relevance"
	ModrinthSortDownloads = "downloads"
	ModrinthSortFollows   = "follows"
	ModrinthSortNewest    = "newest"
	ModrinthSortUpdated   = "updated"
)

// PackInstallState tracks a Modrinth modpack install running in the
// background. It lives outside the modal/search state so closing and
// reopening the New Instance dialog does not hide or reset it.
type PackInstallState struct {
	Active       bool
	PackTitle    string
	Version      string
	InstanceName string
	Done         int64
	Total        int64
	Error        string
}

// ModrinthState is the Modrinth browser dialog state for one instance.
type ModrinthState struct {
	InstanceID string
	// ForCreate marks the modpack picker hosted by the New Instance dialog:
	// no instance context, and installing creates a new instance named by
	// the Create dialog.
	ForCreate bool
	Kind      string
	Query     string
	Sort      string
	// FilterVersion and FilterLoader narrow the search and version list.
	// Empty means "any"; instance browsers default to the instance's
	// Minecraft version and loader.
	FilterVersion  string
	FilterLoader   string
	VersionOptions []string
	// Page is the 1-based result page; Total is the API's total_hits.
	Page    int
	Total   int
	Loading bool
	// LoadingVersions is true while a selected project's version list
	// is being fetched (distinct from search Loading).
	LoadingVersions bool
	Installing      bool
	Error           string

	Results []content.SearchHit
	Icons   map[string]*ui.Bitmap

	SelectedID        string
	SelectedSlug      string
	SelectedTitle     string
	Versions          []content.Version
	SelectedVersionID string
	Dependencies      []content.ResolvedDependency

	// Worlds and World are used when Kind is datapack: the destination
	// world the datapack will be installed into.
	Worlds []content.World
	World  string

	ProgressDone  int64
	ProgressTotal int64
}

func modrinthStatesEqual(x, y ModrinthState) bool {
	return x.InstanceID == y.InstanceID && x.ForCreate == y.ForCreate && x.Kind == y.Kind && x.Query == y.Query &&
		x.Sort == y.Sort && x.FilterVersion == y.FilterVersion && x.FilterLoader == y.FilterLoader &&
		slices.Equal(x.VersionOptions, y.VersionOptions) &&
		x.Page == y.Page && x.Total == y.Total &&
		x.Loading == y.Loading && x.LoadingVersions == y.LoadingVersions && x.Installing == y.Installing &&
		x.Error == y.Error && slices.EqualFunc(x.Results, y.Results, func(a, b content.SearchHit) bool { return reflect.DeepEqual(a, b) }) &&
		bitmapsEqual(x.Icons, y.Icons) &&
		x.SelectedID == y.SelectedID && x.SelectedSlug == y.SelectedSlug &&
		x.SelectedTitle == y.SelectedTitle && slices.EqualFunc(x.Versions, y.Versions, func(a, b content.Version) bool { return reflect.DeepEqual(a, b) }) &&
		x.SelectedVersionID == y.SelectedVersionID && slices.Equal(x.Dependencies, y.Dependencies) &&
		slices.Equal(x.Worlds, y.Worlds) && x.World == y.World &&
		x.ProgressDone == y.ProgressDone && x.ProgressTotal == y.ProgressTotal
}

// InitModrinth creates the browser signals. Called from InitContent.
func (a *App) InitModrinth() {
	a.Modrinth = ui.NewSignalFunc(ModrinthState{Sort: ModrinthSortRelevance, Page: 1}, modrinthStatesEqual)
	a.ModrinthOpen = ui.NewSignal(false)
	a.PackInstall = ui.NewSignal(PackInstallState{})
	a.modrinthIcons = map[string]*ui.Bitmap{}
}

func (a *App) modrinthInstanceID() string {
	if a.Detail != nil && a.Detail.Peek().ID != "" {
		return a.Detail.Peek().ID
	}
	if a.Selected != nil {
		return a.Selected.Peek()
	}
	return ""
}

// modrinthInstanceDefaults returns the Minecraft version and loader of
// an instance, used to pre-fill the browser filters.
func (a *App) modrinthInstanceDefaults(id string) (mcVersion, loader string) {
	if id == "" {
		return "", ""
	}
	if a.Detail != nil && a.Detail.Peek().ID == id {
		d := a.Detail.Peek()
		return d.MCVersion, d.Loader
	}
	if a.Instances != nil {
		if inst, err := a.Instances.Get(id); err == nil && inst != nil {
			return inst.MCVersion, string(inst.Loader)
		}
	}
	return "", ""
}

// loadModrinthVersionOptions fills the Minecraft version filter list.
func (a *App) loadModrinthVersionOptions() {
	if a.Modrinth == nil || a.Home == nil {
		return
	}
	go func() {
		versions, err := a.Home.SupportedVersions("vanilla")
		if err != nil || len(versions) == 0 {
			return
		}
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				s.VersionOptions = versions
				return s
			})
		})
	}()
}

// OpenModrinthBrowser opens the browser for one content kind and loads
// the first result page.
func (a *App) OpenModrinthBrowser(kind string) {
	if a.Modrinth == nil || a.ContentSvc == nil {
		return
	}
	id := a.modrinthInstanceID()
	if id == "" {
		return
	}
	if kind == "" {
		kind = "mod"
	}
	mcVersion, loader := a.modrinthInstanceDefaults(id)
	state := ModrinthState{
		InstanceID:    id,
		Kind:          kind,
		Sort:          ModrinthSortRelevance,
		FilterVersion: mcVersion,
		FilterLoader:  loader,
		Page:          1,
	}
	if a.Modrinth != nil {
		state.VersionOptions = a.Modrinth.Peek().VersionOptions
	}
	a.Modrinth.Set(state)
	if a.ModrinthOpen != nil {
		a.ModrinthOpen.Set(true)
	}
	a.loadModrinthVersionOptions()
	a.SearchModrinthBrowser()
}

// SetModrinthFilter changes the Minecraft version / loader filter and
// re-runs the search from page 1.
func (a *App) SetModrinthFilter(version, loader string) {
	if a.Modrinth == nil {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.FilterVersion = version
		s.FilterLoader = loader
		s.Page = 1
		s.Total = 0
		return s
	})
	a.SearchModrinthBrowser()
}

// OpenModrinthModpacksForCreate prepares the Modrinth modpack browser
// embedded in the New Instance dialog (no instance context, no version or
// loader filter until the user picks one).
func (a *App) OpenModrinthModpacksForCreate() {
	if a.Modrinth == nil || a.ContentSvc == nil {
		return
	}
	state := ModrinthState{
		Kind:       "modpack",
		Sort:       ModrinthSortRelevance,
		Page:       1,
		ForCreate:  true,
		InstanceID: "",
	}
	state.VersionOptions = a.Modrinth.Peek().VersionOptions
	a.Modrinth.Set(state)
	a.loadModrinthVersionOptions()
	a.SearchModrinthBrowser()
}

// CloseModrinthBrowser hides the browser dialog.
func (a *App) CloseModrinthBrowser() {
	if a.ModrinthOpen != nil {
		a.ModrinthOpen.Set(false)
	}
}

// SetModrinthQuery updates the search text.
func (a *App) SetModrinthQuery(v string) {
	if a.Modrinth == nil {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState { s.Query = v; return s })
}

// SetModrinthKind switches the browsed project type and re-searches.
func (a *App) SetModrinthKind(kind string) {
	if a.Modrinth == nil {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.Kind = kind
		s.Page = 1
		s.Total = 0
		s.SelectedID = ""
		s.Versions = nil
		s.SelectedVersionID = ""
		s.Dependencies = nil
		return s
	})
	a.SearchModrinthBrowser()
}

// SetModrinthSort switches result ordering and re-searches.
func (a *App) SetModrinthSort(sort string) {
	if a.Modrinth == nil {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState { s.Sort = sort; s.Page = 1; s.Total = 0; return s })
	a.SearchModrinthBrowser()
}

// SetModrinthVersion selects a version and reloads its dependencies.
func (a *App) SetModrinthVersion(versionID string) {
	if a.Modrinth == nil {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.SelectedVersionID = versionID
		s.Dependencies = nil
		return s
	})
	a.loadModrinthDependencies(versionID)
}

// SetModrinthWorld selects the destination world for datapack installs
// and refreshes Installed badges for the results against that world.
func (a *App) SetModrinthWorld(name string) {
	if a.Modrinth == nil || name == "" {
		return
	}
	st := a.Modrinth.Peek()
	if st.World == name {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState { s.World = name; return s })
	if a.ContentSvc == nil || st.InstanceID == "" || st.Kind != "datapack" {
		return
	}
	svc := a.ContentSvc
	instanceID, kind, versionID := st.InstanceID, st.Kind, st.SelectedVersionID
	hitsCopy := append([]content.SearchHit(nil), st.Results...)
	go func() {
		updated := svc.EnrichModrinthInstalled(instanceID, kind, name, hitsCopy)
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				if s.InstanceID != instanceID || s.Kind != kind || s.World != name {
					return s
				}
				s.Results = updated
				return s
			})
			if versionID != "" {
				a.loadModrinthDependencies(versionID)
			}
		})
	}()
}

// SearchModrinthBrowser runs the current search in the background.
func (a *App) SearchModrinthBrowser() {
	if a.Modrinth == nil || a.ContentSvc == nil {
		return
	}
	st := a.Modrinth.Peek()
	page := st.Page
	if page < 1 {
		page = 1
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.Loading = true
		s.Error = ""
		return s
	})
	keepSelectedID := st.SelectedID
	keepVersionID := st.SelectedVersionID
	svc := a.ContentSvc
	go func() {
		ctx := context.Background()
		var worlds []content.World
		world := st.World
		if st.Kind == "datapack" && st.InstanceID != "" {
			worlds, _ = svc.ListWorlds(st.InstanceID)
			valid := false
			for _, w := range worlds {
				if w.Name == world {
					valid = true
					break
				}
			}
			if !valid {
				world = ""
				for _, w := range worlds {
					if w.HasLevelDat {
						world = w.Name
						break
					}
				}
				if world == "" && len(worlds) > 0 {
					world = worlds[0].Name
				}
			}
		}
		searchWorld := ""
		if st.Kind == "datapack" {
			searchWorld = world
		}
		hits, total, err := svc.SearchModrinthWithTotal(ctx, st.InstanceID, content.SearchOptions{
			Query: st.Query, Kind: st.Kind, Sort: st.Sort, Limit: ContentPageSize,
			Offset:    (page - 1) * ContentPageSize,
			MCVersion: st.FilterVersion, Loader: st.FilterLoader, World: searchWorld,
		})
		icons := map[string]*ui.Bitmap{}
		if err == nil {
			icons = a.fetchModrinthIcons(ctx, svc, hits)
		}
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				if s.InstanceID != st.InstanceID || s.Kind != st.Kind ||
					s.FilterVersion != st.FilterVersion || s.FilterLoader != st.FilterLoader ||
					s.Page != page {
					return s
				}
				s.Loading = false
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.Results = hits
				s.Icons = icons
				s.Total = total
				if st.Kind == "datapack" {
					s.Worlds = worlds
					s.World = world
				}
				return s
			})
			if err != nil || len(hits) == 0 {
				return
			}
			keep := false
			for _, hit := range hits {
				if hit.ProjectID == keepSelectedID && keepSelectedID != "" {
					keep = true
					break
				}
			}
			if keep {
				if keepVersionID != "" {
					a.loadModrinthDependencies(keepVersionID)
				}
				return
			}
			a.SelectModrinthProject(hits[0].ProjectID)
		})
	}()
}

// fetchModrinthIcons returns decoded icons for the hits, reusing the
// app-level cache and fetching missing ones with a small worker pool.
func (a *App) fetchModrinthIcons(ctx context.Context, svc *services.ContentService, hits []content.SearchHit) map[string]*ui.Bitmap {
	icons := map[string]*ui.Bitmap{}
	var missing []content.SearchHit
	a.modrinthIconsMu.Lock()
	for _, hit := range hits {
		if bmp, ok := a.modrinthIcons[hit.ProjectID]; ok {
			icons[hit.ProjectID] = bmp
			continue
		}
		if hit.IconURL != "" {
			missing = append(missing, hit)
		}
	}
	a.modrinthIconsMu.Unlock()
	if len(missing) == 0 {
		return icons
	}

	const workers = 6
	jobs := make(chan content.SearchHit)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for hit := range jobs {
				data, err := svc.ModrinthIconBytes(ctx, hit.IconURL)
				if err != nil {
					continue
				}
				bmp, err := ui.DecodeBitmap(data)
				if err != nil {
					continue
				}
				mu.Lock()
				icons[hit.ProjectID] = bmp
				mu.Unlock()
				a.modrinthIconsMu.Lock()
				a.modrinthIcons[hit.ProjectID] = bmp
				a.modrinthIconsMu.Unlock()
			}
		}()
	}
	for _, hit := range missing {
		if ctx.Err() != nil {
			break
		}
		jobs <- hit
	}
	close(jobs)
	wg.Wait()
	return icons
}

// SelectModrinthProject selects a result and loads its versions.
func (a *App) SelectModrinthProject(projectID string) {
	if a.Modrinth == nil || a.ContentSvc == nil {
		return
	}
	st := a.Modrinth.Peek()
	var hit *content.SearchHit
	for i := range st.Results {
		if st.Results[i].ProjectID == projectID {
			hit = &st.Results[i]
			break
		}
	}
	if hit == nil {
		return
	}
	if st.ForCreate && a.Create != nil {
		cur := a.Create.Peek()
		if strings.TrimSpace(cur.Name) == "" || cur.Name == st.SelectedTitle {
			a.Create.Update(func(c CreateState) CreateState { c.Name = hit.Title; return c })
		}
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.SelectedID = hit.ProjectID
		s.SelectedSlug = hit.Slug
		s.SelectedTitle = hit.Title
		s.Versions = nil
		s.SelectedVersionID = ""
		s.Dependencies = nil
		s.LoadingVersions = true
		s.Error = ""
		return s
	})
	svc := a.ContentSvc
	filterVersion, filterLoader := st.FilterVersion, st.FilterLoader
	go func() {
		versions, err := svc.ModrinthVersions(context.Background(), projectID, st.Kind, filterVersion, filterLoader)
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				if s.SelectedID != projectID {
					return s
				}
				s.LoadingVersions = false
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.Versions = versions
				if len(versions) > 0 {
					s.SelectedVersionID = versions[0].ID
				}
				return s
			})
			if err == nil && len(versions) > 0 {
				a.loadModrinthDependencies(versions[0].ID)
			}
		})
	}()
}

func (a *App) loadModrinthDependencies(versionID string) {
	if a.Modrinth == nil || a.ContentSvc == nil || versionID == "" {
		return
	}
	st := a.Modrinth.Peek()
	svc := a.ContentSvc
	go func() {
		kind := ""
		filterVersion, filterLoader, world := "", "", ""
		if a.Modrinth != nil {
			cur := a.Modrinth.Peek()
			kind = cur.Kind
			filterVersion, filterLoader = cur.FilterVersion, cur.FilterLoader
			if kind == "datapack" {
				world = cur.World
			}
		}
		deps, err := svc.ModrinthDependencies(context.Background(), st.InstanceID, versionID, kind, filterVersion, filterLoader, world)
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				if s.SelectedVersionID != versionID {
					return s
				}
				if kind == "datapack" && s.World != world {
					return s
				}
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.Dependencies = deps
				return s
			})
		})
	}()
}

// InstallSelectedModrinth installs the selected version (with required
// dependencies) into the instance.
func (a *App) InstallSelectedModrinth() {
	if a.Modrinth == nil || a.ContentSvc == nil {
		return
	}
	st := a.Modrinth.Peek()
	if st.Installing || st.SelectedVersionID == "" || (st.InstanceID == "" && !st.ForCreate) {
		return
	}
	if st.Kind == "datapack" && st.World == "" {
		a.Modrinth.Update(func(s ModrinthState) ModrinthState {
			s.Error = "Pick a world for this datapack first."
			return s
		})
		return
	}
	if st.Kind == "modpack" {
		a.installSelectedModpack(st)
		return
	}
	instanceID := st.InstanceID
	req := content.InstallRequest{Kind: st.Kind, VersionID: st.SelectedVersionID, World: st.World}
	svc := a.ContentSvc

	a.Modrinth.Update(func(s ModrinthState) ModrinthState {
		s.Installing = true
		s.Error = ""
		s.ProgressDone = 0
		s.ProgressTotal = 0
		return s
	})
	if a.Content != nil {
		a.Content.Update(func(v ContentState) ContentState { v.Busy = true; return v })
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.contentCancel = cancel

	progress := func(done, total int64) {
		a.post(func() {
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				s.ProgressDone = done
				s.ProgressTotal = total
				return s
			})
		})
	}
	go func() {
		_, err := svc.InstallModrinthContent(ctx, instanceID, req, progress)
		cancel()
		a.post(func() {
			a.contentCancel = nil
			if a.Content != nil {
				a.Content.Update(func(v ContentState) ContentState { v.Busy = false; return v })
			}
			a.Modrinth.Update(func(s ModrinthState) ModrinthState {
				s.Installing = false
				if err != nil {
					s.Error = err.Error()
				}
				return s
			})
			if err == nil {
				a.LoadContent(instanceID)
				a.SearchModrinthBrowser()
			}
		})
	}()
}

// CancelModrinthInstall cancels the running browser install, if any.
func (a *App) CancelModrinthInstall() {
	if a.contentCancel != nil {
		a.contentCancel()
	}
}

func (a *App) installSelectedModpack(st ModrinthState) {
	if a.PackInstall == nil || a.PackInstall.Peek().Active {
		return
	}
	svc := a.ContentSvc
	versionID := st.SelectedVersionID
	name := ""
	if st.ForCreate && a.Create != nil {
		name = strings.TrimSpace(a.Create.Peek().Name)
	}
	versionLabel := ""
	for _, v := range st.Versions {
		if v.ID == versionID {
			versionLabel = v.VersionNumber
			if versionLabel == "" {
				versionLabel = v.Name
			}
			break
		}
	}
	packTitle := st.SelectedTitle
	if packTitle == "" {
		packTitle = name
	}

	a.PackInstall.Set(PackInstallState{
		Active:       true,
		PackTitle:    packTitle,
		Version:      versionLabel,
		InstanceName: name,
	})
	ctx, cancel := context.WithCancel(context.Background())
	a.contentCancel = cancel

	progress := func(done, total int64) {
		a.post(func() {
			a.PackInstall.Update(func(p PackInstallState) PackInstallState {
				p.Done = done
				p.Total = total
				return p
			})
		})
	}
	go func() {
		result, err := svc.InstallModpack(ctx, versionID, name, progress)
		cancel()
		a.post(func() {
			a.contentCancel = nil
			cancelled := isCancelledServiceError(err)
			a.PackInstall.Update(func(p PackInstallState) PackInstallState {
				p.Active = false
				if err != nil && !cancelled {
					p.Error = err.Error()
				}
				return p
			})
			if err != nil {
				if cancelled {
					return
				}
				if a.CreateOpen != nil && a.CreateOpen.Peek() {
					a.Create.Update(func(c CreateState) CreateState { c.Error = err.Error(); return c })
				}
				return
			}
			a.CloseModrinthBrowser()
			if st.ForCreate && a.CreateOpen != nil && a.CreateOpen.Peek() {
				a.CloseCreate()
			}
			if a.Home == nil {
				return
			}
			if list, listErr := a.Home.ListInstances(); listErr == nil {
				a.SetInstances(list)
			}
			if a.Selected != nil {
				a.Selected.Set(result.InstanceID)
			}
			newID := result.InstanceID
			go func() {
				_ = a.Home.InstallInstance(newID)
				a.post(func() {
					if list, listErr := a.Home.ListInstances(); listErr == nil {
						a.SetInstances(list)
					}
				})
			}()
		})
	}()
}

func isCancelledServiceError(err error) bool {
	if err == nil {
		return false
	}
	var se *services.ServiceError
	return errors.As(err, &se) && se.Code == services.ErrCodeCancelled
}

// ClearPackInstallError dismisses a finished modpack install failure.
func (a *App) ClearPackInstallError() {
	if a.PackInstall == nil {
		return
	}
	a.PackInstall.Update(func(p PackInstallState) PackInstallState {
		p.Error = ""
		return p
	})
}

// SetModrinthPage jumps to a 1-based Modrinth results page and loads it.
func (a *App) SetModrinthPage(page int) {
	if a.Modrinth == nil || page < 1 {
		return
	}
	st := a.Modrinth.Peek()
	last := PageCount(st.Total)
	if page > last {
		page = last
	}
	if page == st.Page && !st.Loading {
		return
	}
	a.Modrinth.Update(func(s ModrinthState) ModrinthState { s.Page = page; return s })
	if a.ContentSvc != nil {
		a.SearchModrinthBrowser()
	}
}
