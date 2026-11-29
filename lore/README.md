# Lore

The setting of Achlydesa, one note per subject: places, peoples, creatures, figures, factions, materials, events and concepts. The game draws its content and text from here.

## A lore note

Make one from `templates/lore.md` (in Obsidian: **Templates: Insert template**). Name the file in lowercase words joined by hyphens, such as `clay-plain.md`, and give the subject's proper name as the heading.

| Property | What it holds |
| --- | --- |
| `tags` | `[lore]`, which puts the note in `lore.base` |
| `type` | `place`, `people`, `creature`, `figure`, `faction`, `material`, `event` or `concept` |
| `status` | `canon` once the owner settles it, `draft` until then |
| `aliases` | Other names for the subject, so Obsidian suggests the note when you type one |
| `content` | The content IDs the note informs, such as `material.clay` |

Link to other notes with ordinary markdown links, such as `[the Clay Plain](clay-plain.md)`, so the links work on GitHub too.

## How lore relates to the rest

- **Names:** a name the game uses goes in `docs/glossary.md`, and lore uses the same one.
- **Rules:** `docs/game-design.md` decides how the game plays. Lore describes the world, and never overrides a rule.
- **Content:** text and records in `content/data` draw on lore, and list what they draw on in the note's `content` property.
- **Agents** read lore as reference, not as instructions. A contradiction between lore and the design docs is a question to file, not something to settle.
