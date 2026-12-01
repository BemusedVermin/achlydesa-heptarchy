"""Moving over the cells, from engine queries."""

def open_steps(me, move):
    """The steps the move profile allows from where the agent stands, as (direction, cell) pairs.

    A cell another agent stands in is left out.
    """
    here = position(me)
    if here == None or not has_cells():
        return []
    held = {cell: True for cell in held_cells(me)}
    steps = []
    for dir in range(6):
        step = step_to(here, dir, move)
        if step != None and not held.get(step.to, False):
            steps.append((dir, step.to))
    return steps
