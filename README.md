# picocalc-common
Common code for using go with the Clockwork PicoCalc

## Overview

This project was created as a way to formalize the code found at [rpngo][rpngo] and [tinygo-picocalc][tinygo-picocalc]. The goal of this libarry is to provide a basic level of interaction with the PicoCalc hardware (screen, keyboard, battery). A sample application is provided to test out many of the features and is not intended to be of any use to anyone.

## Objects Shown

From the sample app, many objects are displayed after events happen so that it can be told where in the process the app failed based on what is displayed.

[![Screen shot](images/screen_small.png)](images/screen.png)

1. Screen initiallized (not shown)
2. Text display at an angle
3. Draw of three color bars on right side
4. Keyboard setup (not shown)
5. Box around screen
6. Sound initialized and played
7. Nested circles
8. Triagle
9. Arrow
10. Event loop started (not shown)
    1. Many keys play sounds
    2. X is a pointer moved with arrow keys
    3. event loop sleep

## Code

There is a minimalistic main() function which does not do much. The package is inteded to be a library to pull into your projects and has the following imports:

* `github.com/jceaser/picocalc-common/i2ckbd` - everything through the i2c, like the keyboard
* `github.com/jceaser/picocalc-common/ili948x` - the screen
* `github.com/jceaser/picocalc-common/util` - general code

Example usage:

	//go:build tinygo
	package main
	import (
		"github.com/jceaser/picocalc-common/util"
		"github.com/jceaser/picocalc-common/ili948x"
	)
	func main() {
		if util.Version() >= 0.1 {
			ili948x.InitDisplay()
		}
	}

## Other projects

* https://github.com/clockworkpi/PicoCalc/tree/master/Code/picocalc_keyboard
* https://github.com/tinygo-org/tinyfont/blob/release/tinyfont.go
* https://pkg.go.dev/github.com/tinygo-org/tinygo/src/machine

## Credit

Most of this code I got from [MatttWach@github][matt-watch]. His example project [tinygo-picocalc][tinygo-picocalc] was the primary reason I bought a PicoCalc. I wanted to be able to do what he did and port some of my less polished [tools][gotools-rpn] over and see if they worked.

The battery code was inspired by [Cayote-OS][c-battry].

----

License: None as of yet. Many of these sources I read do not have a license, so I'm inclined to go with something pretty open but friendly to anyone who wants to try to earn a living. My intent is to apply the MIT License here as I have used that in some of my own code. TBD.

[matt-watch]: https://github.com/mattwach/
[rpngo]: https://github.com/mattwach/rpngo
[tinygo-picocalc]: https://github.com/mattwach/tinygo_picocalc
[gotools-rpn]: https://github.com/jceaser/gotools/blob/master/rpn.go
[c-battry]: https://github.com/laingcc/Picocalc-Coyote-OS/blob/master/i2ckbd/i2ckbd.c
