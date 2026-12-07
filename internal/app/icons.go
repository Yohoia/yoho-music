package app

import (
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/app/icon"
)

var (
	iconPlay           = icon.Solid("play")
	iconPause          = icon.Solid("pause")
	iconNext           = icon.Solid("skip-forward")
	iconPrev           = icon.Solid("skip-back")
	iconShuffle        = icon.Solid("shuffle")
	iconRepeat         = icon.Solid("repeat")
	iconRepeat1        = icon.Solid("repeat-1")
	iconVolume         = icon.Solid("volume")
	iconVolumeMid      = icon.Solid("volume-2")
	iconVolumeLow      = icon.Solid("volume-1")
	iconMute           = icon.Solid("volume-x")
	iconSearch         = icon.Solid("search")
	iconCalendar       = icon.Solid("calendar")
	iconAlbum          = icon.Solid("disc")
	iconPlaylist       = icon.Solid("playlist")
	iconStar           = icon.Solid("star")
	iconFolder         = icon.Solid("folder")
	iconCharts         = icon.Solid("chart-bar")
	iconQueue          = icon.Solid("rows")
	iconMinimize2      = icon.Solid("minimize")
	iconMaximize2      = icon.Solid("maximize")
	iconLyrics         = icon.Solid("message-square-text")
	iconDown           = icon.Solid("chevron-down")
	iconBack           = icon.Solid("chevron-left")
	iconNote           = icon.Solid("music-2")
	iconHeart          = icon.Outline("heart")
	iconHeartFill      = icon.Solid("heart")
	iconUser           = icon.Solid("user")
	iconPodcast        = icon.Solid("podcast")
	iconRadio          = icon.Solid("radio-tower")
	iconThumb          = icon.Outline("thumbs-up")
	iconThumbFill      = icon.Solid("thumbs-up")
	iconComment        = icon.Solid("message-circle")
	iconPlus           = icon.Solid("plus")
	iconCheck          = icon.Solid("check")
	iconX              = icon.Solid("x")
	iconMore           = icon.Solid("more-horizontal")
	iconCompass        = icon.Solid("compass")
	iconBookmark       = icon.Solid("bookmark")
	iconStore          = icon.Solid("store")
	iconClock          = icon.Solid("clock")
	iconLaptop         = icon.Solid("laptop")
	iconDatabase       = icon.Solid("database")
	iconFlask          = icon.Solid("flask")
	iconRefresh        = icon.Solid("rotate-cw")
	iconSettings       = icon.Solid("settings")
	iconGlobe          = icon.Solid("globe")
	iconTerminal       = icon.Solid("terminal")
	iconSignOut        = icon.Solid("log-out")
	iconShuffleOutline = icon.Outline("shuffle")
	iconRepeatOutline  = icon.Outline("repeat")
	iconQueueOutline   = icon.Outline("rows")
	iconLyricsOutline  = icon.Outline("message-square-text")
)

// navIcon is the icon a source names for an entry of the sidebar.
func navIcon(name string) *ui.SVG {
	switch name {
	case "home", "discover":
		return iconCompass
	case "album":
		return iconAlbum
	case "bookmark":
		return iconBookmark
	case "artist":
		return iconUser
	case "playlist", "playlists":
		return iconPlaylist
	case "radio":
		return iconRadio
	case "podcast":
		return iconPodcast
	case "chart":
		return iconCharts
	case "calendar":
		return iconCalendar
	case "clock", "history", "recent":
		return iconClock
	case "heart":
		return iconHeartFill
	case "search":
		return iconSearch
	case "star":
		return iconStar
	}
	return iconNote
}
