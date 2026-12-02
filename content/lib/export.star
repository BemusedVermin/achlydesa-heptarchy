"""The deep's export schedule."""

def export_if_due():
    """Begins an export when today has reached the next export day, then draws the day of the one after."""
    first, shortest, longest = export_schedule()
    due = next_export_day()
    if due == 0:
        due = first
        set_next_export_day(due)
    today = day()
    if today < due:
        return
    begin_export()
    set_next_export_day(today + shortest + random_int("clock.exports", longest - shortest + 1))
