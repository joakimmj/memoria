# mia-engram(5)

## NAME

mia-engram - the engram file: its header, links and tasks

## DESCRIPTION

An engram is a markdown file directly in a brain's folder. Its filename is its
identity: links name it, and no two engrams of a brain share one. Any `.md`
file is an engram; everything below is optional. In order, a file holds:

- frontmatter: a block between two `---` lines, the first on line 1. It is
  kept as it is. An opening `---` never closed is not frontmatter.
- the `SYNAPSES` block: the engram's links to others by field, directly under
  the frontmatter, or on line 1 without one.
- a blank line, then the body.

**The SYNAPSES block.** It sits between two marker lines, one list item per
synapse field of mia-config(5), sorted by name, and ends with `***`. A field
holds links separated by commas, all on its line; the text of a link is the
engram's filename without `.md`.

A link counts when it names a `.md` file in the same folder; a leading `./`
and anything from `#` on are ignored. A field written on two lines is read as
one.

The block may be edited by hand. Whenever **mia** writes it, the whole block is
regenerated: a field the config does not name is kept, while any other line,
and anything in a field that is not a link to an engram, is dropped. A block
with no field to show is left out.

**The body.** Outside fenced code:

- the first heading with text is the engram's title; without one, the title is
  the filename without `.md`.
- a link to a `.md` file in the same folder is a link to that engram. Images
  and links in code spans do not count.
- a list item whose marker is one of `engrams.task_markers` (mia-config(5)) is
  a task, such as `- [ ] Call Alice`. The marker is followed by a space, so
  `- [Note](note.md)` is an item holding a link.

## EXAMPLES

```
---
source: meeting
---
<!-- SYNAPSES -->
- **down:** [2026-08-03_follow_up](2026-08-03_follow_up.md)
- **up:**
***
<!-- /SYNAPSES -->

# Project X

Continues [the kickoff](2026-07-30_kickoff.md).

- [ ] Call Alice
- [x] Book a room
```

## SEE ALSO

mia-engram(1), mia-create-engram(1), mia-attach-synapse(1), mia-tasks(1),
mia-config(5)
