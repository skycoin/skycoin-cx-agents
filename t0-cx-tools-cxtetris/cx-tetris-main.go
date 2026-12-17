// Command cx-tetris is cx with the tcell library of github.com/skycoin/skycoin-cx-tcell
// and the sound library of github.com/skycoin/skycoin-cx-sound, the cx the CX Tetris
// runs on.
package main

import (
	cxsound "github.com/skycoin/skycoin-cx-sound"
	cxtcell "github.com/skycoin/skycoin-cx-tcell"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxtcell.Library(), cxsound.Library()) }
