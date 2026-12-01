"""Target pickers: what an agent's planned step aims at."""

load("//content/lib/move.star", "open_steps")

def flee(me, move, fighter):
    """Steps to the open neighbouring cell farthest from the nearest hostile the agent believes near.

    An agent with no cell that gets it farther is handed to the fighter controller instead.
    """
    here = position(me)
    if here == None or not has_cells():
        return None
    sense(me)
    foes = believed_hostiles(me)
    if not foes:
        return None
    best, best_gap = None, _gap(here, foes)
    for dir, to in open_steps(me, move):
        gap = _gap(to, foes)
        if gap > best_gap:
            best, best_gap = dir, gap
    if best == None:
        delegate(me, fighter)
        return None
    return {"dir": best}

def flee_finished(me, move, fighter):
    """The flight is over once no hostile is believed near."""
    return not believed_hostiles(me)

def _gap(cell, foes):
    return min([distance(cell, foe) for foe in foes])
