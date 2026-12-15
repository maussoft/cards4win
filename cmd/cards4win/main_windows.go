// Command cards4win is a collection of card games for Windows: Solitaire,
// FreeCell and Spider, without ads, account or subscription.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/maussoft/cards4win/internal/diag"
	"github.com/maussoft/cards4win/internal/ui"
	"github.com/maussoft/cards4win/internal/update"
	wui "github.com/rodrigocfd/windigo/ui"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded
	diag.Start("cards4win", version, update.Verify)

	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "cards4win", "cards4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	diag.Exit(ui.Run(version))
}
