"""Resting a day in a bed."""

load("//content/lib/body.star", "heal")

def rest(who, affordance, reach):
    """Makes the nearest bed the place each resting body's party wakes after a wipe, and mends each of its attached parts by one."""
    for me in who:
        bed = _bed(me, affordance, reach)
        party = target_of(me, "member_of")
        if bed != None and party != None:
            set(party, "rest_place", position(bed))
        heal(sources_of(me, "part_of"), 1)

def no_bed(who, affordance, reach):
    """Refuses a rest with no bed giving the affordance within reach."""
    for me in who:
        if _bed(me, affordance, reach) == None:
            return "text.explore.no_rest"
    return None

def _bed(me, affordance, reach):
    here = position(me)
    if here == None:
        return None
    return nearest(here, affordance, reach)
