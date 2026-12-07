package game

import "strconv"

// Group is a set of players who play together. Its fields are guarded
// by the registry lock, like Player.room.
type Group struct {
	ID      string
	leader  *Player
	members map[*Player]bool
	invited map[*Player]bool
}

// CreateGroup makes player the leader of a new group and returns its
// ID, or ErrAlreadyInGroup if they already belong to one.
func (s *State) CreateGroup(player *Player) (string, error) {
	return s.Players.createGroup(player)
}

// createGroup is CreateGroup for the registry, under r.mu.
func (r *Registry) createGroup(player *Player) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if player.group != nil {
		return "", ErrAlreadyInGroup
	}
	r.nextGroupID++
	group := &Group{
		ID:      "g" + strconv.Itoa(r.nextGroupID),
		leader:  player,
		members: map[*Player]bool{player: true},
		invited: map[*Player]bool{},
	}
	player.group = group
	return group.ID, nil
}

// LeaveGroup takes player out of their group, or returns ErrNotInGroup.
func (s *State) LeaveGroup(player *Player) error {
	return s.Players.leaveGroup(player)
}

// leaveGroup is LeaveGroup for the registry, under r.mu.
func (r *Registry) leaveGroup(player *Player) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if player.group == nil {
		return ErrNotInGroup
	}
	r.leaveGroupLocked(player)
	return nil
}

// leaveGroupLocked takes player, who must be in a group, out of it,
// hands the lead to another member if they led it, and tells the
// members left. An empty group is simply dropped. The caller must hold
// r.mu.
func (r *Registry) leaveGroupLocked(player *Player) {
	group := player.group
	delete(group.members, player)
	player.group = nil
	if group.leader == player {
		group.leader = nil
		for member := range group.members {
			group.leader = member
			break
		}
	}
	r.sendGroupLocked(group, nil, groupLeaveEvent(player.Name))
}
