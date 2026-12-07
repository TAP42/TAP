package game

import "errors"

// ErrNameInUse is returned by Registry.Add when another player holds the name.
var ErrNameInUse = errors.New("name already in use")

// ErrNoExit is returned by State.Move when the room has no exit
// in the requested direction.
var ErrNoExit = errors.New("no exit in that direction")

// ErrAlreadyInGroup is returned when a player who is in a group tries
// to create or join another.
var ErrAlreadyInGroup = errors.New("already in a group")

// ErrNotInGroup is returned when a player who is in no group tries a
// group action.
var ErrNotInGroup = errors.New("not in a group")
