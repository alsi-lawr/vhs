package main

import _ "embed"

//go:embed examples/demo.tape
var demoTape []byte

//go:embed frontend/ttyd-1.7.7-xterm5.html
var legacyTtydIndex []byte

//go:embed frontend/ttyd-1.7.7-xterm6.html
var xterm6TtydIndex []byte
