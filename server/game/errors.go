package game

import "errors"

// ErrNameInUse is returned by Registry.Add when another player holds the name.
var ErrNameInUse = errors.New("name already in use")

// ErrNoExit is returned by State.Move when the room has no exit
// in the requested direction.
var ErrNoExit = errors.New("no exit in that direction")
