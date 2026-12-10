package client

const (
	ScreenWidth  = 1280
	ScreenHeight = 800

	UIPadding    = 12
	UIGap        = 10
	SidebarWidth = 340
	HeaderHeight = 64

	ViewportX = UIPadding
	ViewportY = UIPadding + HeaderHeight + UIGap

	ViewportWidth  = ScreenWidth - SidebarWidth - UIPadding*2 - UIGap
	ViewportHeight = ScreenHeight - ViewportY - UIPadding

	SidebarX = ViewportX + ViewportWidth + UIGap
	SidebarY = UIPadding

	SidebarHeight = ScreenHeight - UIPadding*2
)
