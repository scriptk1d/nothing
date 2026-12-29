// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Command showcase is a TailwindAdmin-style desktop component gallery demonstrating
// every package and UI widget in github.com/scriptk1d/nothing.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/conflict"
	"github.com/scriptk1d/nothing/dialog"
	"github.com/scriptk1d/nothing/explorer"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/hexview"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/kanban"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/loading"
	"github.com/scriptk1d/nothing/lockscreen"
	"github.com/scriptk1d/nothing/markdown"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/panel"
	"github.com/scriptk1d/nothing/table"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/transfer"
	"github.com/scriptk1d/nothing/tree"
	"github.com/scriptk1d/nothing/updater"
	"github.com/scriptk1d/nothing/window"
	"github.com/scriptk1d/nothing/workbench"
	"github.com/scriptk1d/nothing/zoom"
)

func showcaseRadPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/4.0))
}

func showcaseRad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(showcaseRadPx(base))
	})
}

type showcaseState struct {
	themeMgr    *theme.Manager
	themeEditor *theme.EditorState
	zoomCtrl    *zoom.Controller
	topoState   *topology.State
	splitTree   *layout.SplitTree
	cmdPalette  *palette.Controller
	keys        *keymap.Registry
	winMgr      *window.Manager
	toastMgr    *feedback.ToastManager
	kanbanBoard *kanban.BoardState
	mdStudio    *markdown.StudioState
	codeEditor  *code.EditorState
	expLeft     *explorer.State
	expRight    *explorer.State
	xferQueue   *transfer.Queue
	formWizard  *form.State
	hexState    *hexview.State
	updCtrl     *updater.Controller
	wbKernel    *workbench.Kernel
	lockState   *lockscreen.State
	conflictSt  *conflict.ModalState
	mainWin     *mygo.Window

	activeSection *ui.Signal[string]
	modalOpen     *ui.Signal[bool]
	statusToast   *ui.Signal[string]
	winMaximized  *ui.Signal[bool]
	previewWinMax *ui.Signal[bool]

	// Embedded tab strip demo state
	demoTabs      *ui.Signal[[]window.TabItem]
	demoActiveTab *ui.Signal[string]

	// Controls & table demo state
	searchQuery    *ui.Signal[string]
	secretText     *ui.Signal[string]
	chipActive     *ui.Signal[bool]
	sortBy         *ui.Signal[string]
	sortDesc       *ui.Signal[bool]
	tablePage      *ui.Signal[int]
	tableSelected  *ui.Signal[map[string]bool]
	regionFilter   *ui.Signal[string]
	timeoutSlider  *ui.Signal[float64]
	replicaStepper *ui.Signal[int]
	savedSplitJSON *ui.Signal[string]

	// Extended widgets demo state (datetime, panel, code)
	pickedDate    *ui.Signal[string]
	pickedTime    *ui.Signal[string]
	rangeStart    *ui.Signal[string]
	rangeEnd      *ui.Signal[string]
	wizardStep    *ui.Signal[int]
	accordionOpen *ui.Signal[map[string]bool]
	drawerOpen    *ui.Signal[bool]
	drawerSide    *ui.Signal[string]
	notesText     *ui.Signal[string]
	virtualSel    *ui.Signal[int]
	pickedColor   *ui.Signal[string]
	tagList       *ui.Signal[[]string]
	radioChoice   *ui.Signal[string]
	droppedFiles  *ui.Signal[[]string]

	// Tree & breadcrumb demo state
	treeFocus  *ui.Signal[string]
	treeSelect *ui.Signal[string]
	dblClick   *tree.DoubleClickTracker

	// Loading animations demo state
	loaderTone     *ui.Signal[string]
	loaderSize     *ui.Signal[string]
	loaderPaused   *ui.Signal[bool]
	loaderSelected *ui.Signal[string]
	loaderBtnBusy  *ui.Signal[bool]
	loaderOverlay  *ui.Signal[bool]
}

type navSection struct {
	ID       string
	Category string
	Label    string
	Badge    string
	Icon     *ui.SVG
}

var sidebarNav = []navSection{
	{ID: "overview", Category: "DASHBOARD", Label: "Overview", Badge: "34", Icon: icons.Home},
	{ID: "platform", Category: "APP PLATFORM", Label: "Updater & Shell", Badge: "NEW", Icon: icons.Refresh},
	{ID: "topology", Category: "VISUALIZATION", Label: "Topology", Badge: "SVG", Icon: icons.Globe},
	{ID: "charts", Category: "VISUALIZATION", Label: "Charts & Metrics", Badge: "GPU", Icon: icons.Cpu},
	{ID: "windows", Category: "WINDOW & CHROME", Label: "Windows & Tabs", Badge: "FLOAT", Icon: icons.Display},
	{ID: "controls", Category: "UI ELEMENTS", Label: "Controls & Table", Icon: icons.Edit},
	{ID: "loading", Category: "UI ELEMENTS", Label: "Loading & Motion", Badge: "12", Icon: icons.Refresh},
	{ID: "enterprise", Category: "UI ELEMENTS", Label: "Date, Panels & Code", Badge: "EDIT", Icon: icons.Calendar},
	{ID: "tree_icons", Category: "UI ELEMENTS", Label: "Tree & Icons", Badge: "79", Icon: icons.Explorer},
	{ID: "files", Category: "WORKSPACE", Label: "Files & Transfers", Badge: "VFS", Icon: icons.Folder},
	{ID: "kanban", Category: "WORKSPACE", Label: "Kanban Board", Badge: "DND", Icon: icons.Container},
	{ID: "split", Category: "WORKSPACE", Label: "Split Panes", Icon: icons.SplitH},
	{ID: "markdown", Category: "STUDIOS", Label: "Markdown Studio", Badge: "GFM", Icon: icons.Edit},
	{ID: "forms_hex", Category: "STUDIOS", Label: "Forms & HexView", Badge: "HEX", Icon: icons.Shield},
	{ID: "devtools", Category: "STUDIOS", Label: "Inspector & Color", Badge: "DIFF", Icon: icons.Settings},
	{ID: "theme", Category: "STUDIOS", Label: "Theme Studio", Badge: "617", Icon: icons.Star},
	{ID: "keymap", Category: "STUDIOS", Label: "Keymap & Palette", Icon: icons.Command},
}

func newShowcaseState() *showcaseState {
	vfs := explorer.SampleMemoryProvider()
	updCtrl, wbKernel, lockSt, conflictSt := newShowcasePlatformState()
	edOpts := code.DefaultEditorOptions("go")
	edOpts.Title = "editor_demo.go"
	edOpts.Height = 200
	edOpts.ShowMinimap = true

	st := &showcaseState{
		themeMgr:    nothing.NewThemeManager("Catppuccin Mocha"),
		themeEditor: nothing.NewThemeEditorState(),
		zoomCtrl:    nothing.NewZoomController(100),
		topoState:   nothing.NewTopologyState(),
		splitTree:   nothing.NewSplitTree("workspace-1"),
		cmdPalette:  nothing.NewPaletteController(),
		winMgr:      nothing.NewWindowManager(),
		toastMgr:    nothing.NewToastManager(4),
		kanbanBoard: newSampleKanbanBoard(),
		mdStudio:    nothing.NewMarkdownStudioStateWithDocs(markdown.SampleDocuments(), "release-plan"),
		codeEditor: nothing.NewCodeEditorState(`package main

import (
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/conflict"
	"github.com/scriptk1d/nothing/theme"
)

func configureEditor(tm *theme.Manager) *code.EditorState {
	tm.SetRadius(theme.RadiusSharp) // 0px industrial mode
	opts := code.DefaultEditorOptions("go")
	return code.NewEditorState("// GPU text editor ready\n", opts)
}`, edOpts),
		expLeft:    explorer.NewState("left", vfs, "/workspace/src"),
		expRight:   explorer.NewState("right", vfs, "/releases/v0.4.0"),
		xferQueue:  transfer.SampleQueue(),
		formWizard: form.NewState(form.SampleEndpointSchema()),
		hexState:   hexview.NewState(hexview.SampleBinaryPayload()),
		updCtrl:    updCtrl,
		wbKernel:   wbKernel,
		lockState:  lockSt,
		conflictSt: conflictSt,
		keys: nothing.NewKeymapRegistry([]keymap.ActionSpec{
			{ID: "command_palette", Label: "Command Palette", Description: "Search components and switch 617 themes", DefaultBinding: "Ctrl+K"},
			{ID: "tab_overview", Label: "Overview Dashboard", Description: "KPI summary and component directory", DefaultBinding: "Ctrl+1"},
			{ID: "tab_topology", Label: "Topology", Description: "Collapsible multi-level topology canvas & SVG export", DefaultBinding: "Ctrl+2"},
			{ID: "tab_windows", Label: "Windows & Tabs", Description: "Frameless titlebar, floating sub-windows & tab strip", DefaultBinding: "Ctrl+3"},
			{ID: "tab_controls", Label: "Controls & Table", Description: "Buttons, badges, inputs, modals, sortable table", DefaultBinding: "Ctrl+4"},
			{ID: "tab_files", Label: "Files & Transfers", Description: "Dual-pane virtual file explorer & transfer queue", DefaultBinding: "Ctrl+5"},
			{ID: "tab_forms_hex", Label: "Forms & HexView", Description: "Schema-driven form wizard & binary Hex + ASCII inspector", DefaultBinding: "Ctrl+6"},
			{ID: "tab_theme", Label: "Theme Studio", Description: "16-color ANSI editor & JSON/TOML importer", DefaultBinding: "Ctrl+7"},
			{ID: "tab_keymap", Label: "Keymap & Palette", Description: "Live shortcut recorder & conflict detector", DefaultBinding: "Ctrl+8"},
			{ID: "tab_markdown", Label: "Markdown Studio", Description: "CommonMark + GFM editor & live preview", DefaultBinding: "Ctrl+9"},
		}),
		activeSection: ui.NewSignal("overview"),
		modalOpen:     ui.NewSignal(false),
		statusToast:   ui.NewSignal("Ready - press Ctrl+K to open the Command Palette"),
		winMaximized:  ui.NewSignal(false),
		previewWinMax: ui.NewSignal(false),
		demoTabs: ui.NewSignalFunc([]window.TabItem{
			{ID: "tab-dash", Title: "Overview", BadgeHex: "#3b82f6", Pinned: true, Icon: icons.Home},
			{ID: "tab-analytics", Title: "Analytics", BadgeHex: "#f59e0b", Pinned: false, Icon: icons.Display},
			{ID: "tab-data", Title: "Dataset", BadgeHex: "#10b981", Pinned: false, Icon: icons.Database},
		}, nil),
		demoActiveTab:  ui.NewSignal("tab-dash"),
		searchQuery:    ui.NewSignal(""),
		secretText:     ui.NewSignal("sk-demo-nothing-2026"),
		chipActive:     ui.NewSignal(true),
		sortBy:         ui.NewSignal("latency"),
		sortDesc:       ui.NewSignal(false),
		tablePage:      ui.NewSignal(0),
		tableSelected:  table.NewSelectedKeys("edge-gateway-sg", "auth-token-api"),
		regionFilter:   ui.NewSignal("all"),
		timeoutSlider:  ui.NewSignal(120.0),
		replicaStepper: ui.NewSignal(4),
		savedSplitJSON: ui.NewSignal(""),
		pickedDate:     ui.NewSignal("2026-12-27"),
		pickedTime:     ui.NewSignal("14:30"),
		rangeStart:     ui.NewSignal("2026-12-21"),
		rangeEnd:       ui.NewSignal("2026-12-27"),
		wizardStep:     ui.NewSignal(2),
		accordionOpen:  panel.NewOpenKeys("tls"),
		drawerOpen:     ui.NewSignal(false),
		drawerSide:     ui.NewSignal(string(panel.DrawerRight)),
		notesText:      ui.NewSignal("// Editable release notes\nreplicas = 4\nregion = ap-southeast-1"),
		virtualSel:     ui.NewSignal(3),
		pickedColor:    ui.NewSignal("#3b82f6"),
		tagList:        input.NewTagList("pure-go", "zero-coupled", "mygo-gpu"),
		radioChoice:    ui.NewSignal("stable"),
		droppedFiles:   input.NewTagList("gateway.toml", "catppuccin.json"),
		treeFocus:      ui.NewSignal("root"),
		treeSelect:     ui.NewSignal("gateway-01"),
		dblClick:       &tree.DoubleClickTracker{},
		loaderTone:     ui.NewSignal(string(loading.ToneAccent)),
		loaderSize:     ui.NewSignal("30"),
		loaderPaused:   ui.NewSignal(false),
		loaderSelected: ui.NewSignal(string(loading.VariantConic)),
		loaderBtnBusy:  ui.NewSignal(true),
		loaderOverlay:  ui.NewSignal(true),
	}

	graph := topology.BuildSampleGraph()
	st.topoState.SetGraph(&graph, true)
	topoTree := topology.BuildLayout(graph, st.topoState.FilterOptions())
	st.topoState.FitToLayout(topoTree, false)

	st.winMgr.WrapDetachedView = func(inner func()) {
		theme.Bind(st.themeMgr)
		zoom.Bind(st.zoomCtrl)
		inner()
	}
	st.winMgr.OnDockBack = func(sw *window.SubWindow) {
		st.statusToast.Set("Docked " + sw.Title.Peek() + " back into main window")
	}

	st.winMgr.Open(window.SubWindowSpec{
		ID: "metrics", Title: "Cluster Metrics", Badge: "LIVE", Icon: icons.Cpu,
		X: 28, Y: 22, Width: 350, Height: 215,
	})
	st.winMgr.Open(window.SubWindowSpec{
		ID: "inspector", Title: "Route Inspector", Badge: "FLOAT", Icon: icons.Globe,
		X: 406, Y: 44, Width: 370, Height: 215,
	})
	return st
}

func main() {
	shotsDir := flag.String("screenshots", "", "render showcase screenshots for all views into this directory and exit")
	flag.Parse()

	if *shotsDir != "" {
		if err := captureAllScreenshots(*shotsDir); err != nil {
			fmt.Fprintf(os.Stderr, "screenshot generation failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app := newShowcaseState()

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "nothing - Component Gallery",
			Width:             1380,
			Height:            860,
			MinWidth:          960,
			MinHeight:         600,
			TitleBarStyle:     mygo.TitleBarHiddenInset,
			HideWindowButtons: runtime.GOOS != "darwin",
			CornerRadius:      0,
			Page:              zoom.BuildPageOptions(false),
			Content:           ui.View(app.renderRootView),
		})
		app.mainWin = win
		win.OnMaximize(func() {
			app.winMaximized.Set(true)
		})
		win.OnUnmaximize(func() {
			app.winMaximized.Set(false)
		})
	})

	mygo.App.OnWindowAllClosed(func() {
		mygo.App.Quit()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "showcase run error: %v\n", err)
		os.Exit(1)
	}
}

func (a *showcaseState) findSection(id string) navSection {
	for _, sItem := range sidebarNav {
		if sItem.ID == id {
			return sItem
		}
	}
	return sidebarNav[0]
}

func (a *showcaseState) dispatchAction(actionID string) bool {
	switch actionID {
	case "command_palette":
		a.cmdPalette.Toggle()
	case "tab_overview":
		a.activeSection.Set("overview")
	case "tab_topology":
		a.activeSection.Set("topology")
	case "tab_windows":
		a.activeSection.Set("windows")
	case "tab_controls":
		a.activeSection.Set("controls")
	case "tab_files":
		a.activeSection.Set("files")
	case "tab_forms_hex":
		a.activeSection.Set("forms_hex")
	case "tab_theme":
		a.activeSection.Set("theme")
	case "tab_keymap":
		a.activeSection.Set("keymap")
	case "tab_markdown":
		a.activeSection.Set("markdown")
	default:
		return false
	}
	return true
}

func (a *showcaseState) renderRootView() {
	nothing.BindThemeAndZoom(a.themeMgr, a.zoomCtrl)
	a.keys.BindShortcuts(func(actionID string) {
		a.dispatchAction(actionID)
	})
	a.mountCommandPalette()
	a.renderDemoModal()

	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Position(s.Relative),
			s.Background(s.Palette.Background),
		).
		Children(func() {
			// Frameless GPU TitleBar & Window Chrome
			window.RenderTitleBar(window.TitleBarConfig{
				BrandIcon:     icons.Bolt,
				BrandTitle:    "nothing",
				VersionBadge:  nothing.Version,
				EnableOSDrag:  true,
				ShowWinChrome: runtime.GOOS != "darwin",
				CenterTitle: func() string {
					sec := a.findSection(a.activeSection.Get())
					return fmt.Sprintf("nothing — %s", sec.Label)
				},
				Menus: []window.MenuSpec{
					{Label: "Components", Populate: func(m *ui.Menu) {
						for _, item := range sidebarNav {
							sec := item
							m.Item(sec.Label).OnClick(func() { a.activeSection.Set(sec.ID) })
						}
					}},
					{Label: "View", Populate: func(m *ui.Menu) {
						a.zoomCtrl.PopulateMenu(m)
						m.Separator()
						m.Item("Corners: 0px Sharp").OnClick(func() { a.themeMgr.SetRadius(theme.RadiusSharp) })
						m.Item("Corners: 4px Compact").OnClick(func() { a.themeMgr.SetRadius(theme.RadiusCompact) })
						m.Item("Corners: 8px Rounded").OnClick(func() { a.themeMgr.SetRadius(theme.RadiusRounded) })
					}},
					{Label: "Themes", Populate: func(m *ui.Menu) {
						for _, name := range theme.Featured() {
							n := name
							m.Item(n).OnClick(func() { a.themeMgr.SetByName(n) })
						}
					}},
				},
				Controls: window.WindowControlsConfig{
					Window:    a.mainWin,
					Maximized: a.winMaximized,
				},
			})

			// TailwindAdmin-style Shell: Categorized Left Sidebar + Main Content
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				a.renderSidebar()

				ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					a.renderPageHeader()

					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
						ui.Dynamic(func() {
							switch a.activeSection.Get() {
							case "overview":
								a.renderOverviewDemo()
							case "platform":
								a.renderPlatformSection()
							case "topology":
								a.renderTopologyDemo()
							case "charts":
								a.renderChartsDemo()
							case "windows":
								a.renderWindowsDemo()
							case "controls":
								a.renderControlsAndTableDemo()
							case "loading":
								a.renderLoadingDemo()
							case "enterprise":
								a.renderEnterpriseDemo()
							case "tree_icons":
								a.renderTreeAndIconsDemo()
							case "files":
								a.renderFilesAndTransfersDemo()
							case "kanban":
								a.renderKanbanDemo()
							case "split":
								a.renderSplitLayoutDemo()
							case "markdown":
								a.renderMarkdownStudioDemo()
							case "forms_hex":
								a.renderFormsAndHexDemo()
							case "devtools":
								a.renderDevtoolsDemo()
							case "theme":
								a.renderThemeEditorDemo()
							case "keymap":
								a.renderKeymapStudioDemo()
							}
						})
					})

					a.renderStatusBar()
				})
			})
			a.renderDemoDrawer()
			feedback.RenderToastViewport(a.toastMgr)
		})
}

func (a *showcaseState) renderSidebar() {
	ui.Column().Style(
		s.Width(218),
		s.Shrink(0),
		s.Height(s.Fill),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(s.Palette.Border),
		s.Padding(12, 10),
		s.Gap(10),
	).Children(func() {
		// Scrollable categorized menu
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(2), s.Overflow(s.Scroll)).Children(func() {
			ui.Dynamic(func() {
				active := a.activeSection.Get()
				lastCat := ""
				for _, item := range sidebarNav {
					sec := item
					if sec.Category != lastCat {
						topPad := float32(10)
						if lastCat == "" {
							topPad = 2
						}
						lastCat = sec.Category
						ui.Text(sec.Category).Style(
							s.Padding(topPad, 8, 4, 8),
							s.FontSize(9.5),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.TextMuted),
						)
					}

					isActive := active == sec.ID
					bg := s.Color{}
					textCol := s.Palette.TextMuted
					iconCol := s.Palette.TextMuted
					if isActive {
						bg = s.Palette.Accent.Alpha(0.14)
						textCol = s.Palette.Accent
						iconCol = s.Palette.Accent
					}

					ui.Row().
						OnClick(func() { a.activeSection.Set(sec.ID) }).
						Style(
							s.Width(s.Fill),
							s.Height(28),
							s.Padding(0, 8),
							showcaseRad(6),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
							s.Background(bg),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
								ui.Icon(sec.Icon).Style(s.Width(13), s.Height(13), s.TextColor(iconCol), s.Shrink(0))
								ui.Text(sec.Label).Style(
									s.FontSize(11.5),
									s.FontWeight(s.Medium),
									s.TextColor(textCol),
									s.SingleLine(true),
								)
							})
							if sec.Badge != "" {
								ui.Text(sec.Badge).Style(
									s.FontSize(9),
									s.FontWeight(s.Semibold),
									s.TextColor(textCol),
									s.Background(s.Palette.Background),
									s.Padding(1, 5),
									showcaseRad(4),
									s.SingleLine(true),
								)
							}
						})
				}
			})
		})

		// Sidebar footer: Theme quick switcher + Command Palette trigger
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(10),
			showcaseRad(8),
			s.Gap(6),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Active Theme").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { return a.themeMgr.Name.Get() }).Style(
					s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.NoWrap(true), s.Overflow(s.Clip),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				button.SecondarySM("Dark", func() {
					a.themeMgr.SetByName("Catppuccin Mocha")
				})
				button.SecondarySM("Light", func() {
					a.themeMgr.SetByName("Catppuccin Latte")
				})
				button.PrimarySM("Ctrl+K", func() {
					a.cmdPalette.Open()
				})
			})
		})
	})
}

func (a *showcaseState) renderPageHeader() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(44),
		s.Shrink(0),
		s.Padding(0, 16),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Dynamic(func() {
			sec := a.findSection(a.activeSection.Get())
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(sec.Category).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				ui.Text("/").Style(s.FontSize(11), s.TextColor(s.Palette.BorderStrong))
				ui.Text(sec.Label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			button.GhostIconTextPill(icons.Search, "Search components & themes (Ctrl+K)", "Open Command Palette", false, func() {
				a.cmdPalette.Open()
			})
			ui.Dynamic(func() {
				curRad := a.themeMgr.Radius.Get()
				ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
					button.Chip("0px", "Sharp industrial corners (0px)", curRad <= 0.1, func() {
						a.themeMgr.SetRadius(theme.RadiusSharp)
						a.statusToast.Set("Corner radius: 0px Sharp industrial mode")
					})
					button.Chip("4px", "Compact corners (4px)", curRad > 0.1 && curRad < 6, func() {
						a.themeMgr.SetRadius(theme.RadiusCompact)
						a.statusToast.Set("Corner radius: 4px Compact mode")
					})
					button.Chip("8px", "Rounded corners (8px)", curRad >= 6, func() {
						a.themeMgr.SetRadius(theme.RadiusRounded)
						a.statusToast.Set("Corner radius: 8px Rounded mode")
					})
				})
			})
			button.SecondarySM("-", func() { a.zoomCtrl.Step(-1) })
			ui.Text(func() string {
				return fmt.Sprintf("%d%%", a.zoomCtrl.Percent.Get())
			}).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			button.SecondarySM("+", func() { a.zoomCtrl.Step(1) })
			button.SecondarySM("Modal", func() { a.modalOpen.Set(true) })
		})
	})
}

func (a *showcaseState) mountCommandPalette() {
	palette.Mount(a.cmdPalette, func() []palette.Entry {
		entries := make([]palette.Entry, 0, len(sidebarNav)+5)
		for i, item := range sidebarNav {
			sec := item
			var sc command.Shortcut
			if i < 9 {
				sc = command.Shortcut{Mods: ui.Cmd, Key: ui.Key(int(ui.Key1) + i)}
			}
			entries = append(entries, palette.Entry{
				ID: "nav." + sec.ID, Title: sec.Category + ": " + sec.Label,
				Keywords: sec.ID + " " + sec.Label + " " + sec.Category,
				Shortcut: sc,
				OnSelect: func() { a.activeSection.Set(sec.ID) },
			})
		}
		entries = append(entries,
			palette.Entry{
				ID: "action.modal", Title: "Action: Open Compact Modal Dialog (Esc to close)",
				Keywords: "modal dialog overlay backdrop escape",
				OnSelect: func() { a.modalOpen.Set(true) },
			},
			palette.Entry{
				ID: "radius.sharp", Title: "Corners: 0px Sharp Industrial Mode",
				Keywords: "radius corners sharp square 0px industrial",
				OnSelect: func() { a.themeMgr.SetRadius(theme.RadiusSharp) },
			},
			palette.Entry{
				ID: "radius.compact", Title: "Corners: 4px Compact Mode",
				Keywords: "radius corners compact 4px default",
				OnSelect: func() { a.themeMgr.SetRadius(theme.RadiusCompact) },
			},
			palette.Entry{
				ID: "radius.rounded", Title: "Corners: 8px Rounded Mode",
				Keywords: "radius corners rounded 8px pill",
				OnSelect: func() { a.themeMgr.SetRadius(theme.RadiusRounded) },
			},
		)
		entries = append(entries, palette.ThemeEntries(a.themeMgr, false)...)
		return entries
	}, func(id string) {
		a.statusToast.Set("Executed command: " + id)
	})
}

func (a *showcaseState) renderStatusBar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(24),
		s.Shrink(0),
		s.Padding(0, 12),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Text(func() string { return a.statusToast.Get() }).
			Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(func() string {
			return fmt.Sprintf("Theme: %s · Radius: %.0fpx · Zoom: %d%% · Ctrl+K Palette",
				a.themeMgr.Name.Get(), a.themeMgr.Radius.Get(), a.zoomCtrl.Percent.Get())
		}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

func (a *showcaseState) renderDemoModal() {
	dialog.Render(dialog.Config{
		Open:     a.modalOpen,
		Title:    "Atomic Modal Dialog",
		Subtitle: "Zero-coupled dialog.Render (DialogBase + Esc dismiss + focus trap)",
		Width:    460,
		Body: func() {
			ui.Text("Built with github.com/scriptk1d/nothing/dialog and github.com/scriptk1d/nothing/button. Press Escape or click outside to dismiss, or Tab to cycle focus safely inside the modal.").
				Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.Width(s.Fill))
		},
		Footer: func() {
			button.Secondary("Cancel", func() { a.modalOpen.Set(false) })
			button.Primary("Confirm", func() {
				a.modalOpen.Set(false)
				a.statusToast.Set("Atomic modal dialog confirmed")
			})
		},
	})
}
