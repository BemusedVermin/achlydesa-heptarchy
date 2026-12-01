"""Damage and healing of a body's parts, from engine verbs. No tuning numbers live here."""

def damage(parts, amount):
    """Takes amount from each attached part's integrity, never below 0, and severs a part it wears out.

    amount is a number, or a function of the part.
    """
    for part in parts:
        body = target_of(part, "part_of")
        integrity = get(part, "integrity")
        if body == None or integrity == None or integrity <= 0:
            continue
        hit = _amount(amount, part)
        if hit == 0:
            continue
        lost = min(hit, integrity)
        left = add(part, "integrity", -lost)
        emit("combat.part_damaged", body = body, part = part, amount = lost, integrity = left)
        if left == 0:
            sever(part, "worn")

def heal(parts, amount):
    """Restores each attached part's integrity by amount, up to its maximum. A severed part never regrows.

    amount is a number, or a function of the part.
    """
    for part in parts:
        if not alive(part):
            continue
        integrity = get(part, "integrity")
        if integrity == None or target_of(part, "part_of") == None:
            continue
        set(part, "integrity", min(get(part, "max_integrity"), integrity + _amount(amount, part)))

def _amount(amount, part):
    if type(amount) == "builtin_function_or_method" or type(amount) == "function":
        amount = amount(part)
    if amount < 0:
        fail("amount must not be negative, got %d" % amount)
    return amount
