"""What an agent records when it looks: the bodies and landmarks it sees, and the ground."""

def sense(me, at_claim, dead_claim, gives_claim, ground_claim, origin, confidence):
    """Learns from the agent's percept the claims named, at the confidence given.

    A claim left empty is not recorded. Bodies and landmarks are learned in UID order.
    """
    seen = percept(me)
    if at_claim or dead_claim:
        for sighting in seen["visible"]:
            _learn_thing(me, sighting, at_claim, dead_claim, gives_claim, origin, confidence)
    if ground_claim:
        _learn_ground(me, seen, ground_claim, origin, confidence)

def _learn_thing(me, sighting, at_claim, dead_claim, gives_claim, origin, confidence):
    uid = sighting["uid"]
    thing = thing_of(uid)
    is_mark = thing["landmark"] and not thing["body"]
    if not thing["body"] and not (is_mark and gives_claim):
        return
    if at_claim:
        learn(me, uid, at_claim, cell_value(sighting["at"]), origin, confidence)
    if thing["dead"] and dead_claim:
        learn(me, uid, dead_claim, "", origin, confidence)
    # A landmark that gives nothing now is believed to give nothing, not left as remembered.
    if (thing["gives"] or thing["landmark"]) and gives_claim:
        learn(me, uid, gives_claim, ",".join(thing["gives"]), origin, confidence)

def _learn_ground(me, seen, ground_claim, origin, confidence):
    """Learns the decay level of the nearest open cell at each level the agent sees, nearest first.

    Decay varies only with depth, so one cell per level is all a mind needs to head for that ground.
    """
    here = position(me)
    levels = {}
    for depth in range(here.depth - seen["depth"], here.depth + seen["depth"] + 1):
        level = ground_level(depth)
        if level == None:
            return
        levels[depth] = level
    wanted = {level: True for level in levels.values()}
    open_cells = [c["at"] for c in seen["cells"] if not c["solid"] or c["at"] == here]
    nearest_first = sorted(open_cells, key = lambda c: (distance(here, c), c.depth, c.r, c.q))
    for cell in nearest_first:
        if not wanted:
            break
        level = levels[cell.depth]
        if level in wanted:
            wanted.pop(level)
            learn_cell(me, cell, ground_claim, str(level), origin, confidence)
