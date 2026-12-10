---
status: done
created: 2026-12-10
updated: 2026-12-10
---

# Filter without a tag

Tags filter lists in the kitchen (`/recipes`) and the search (`/search`). Besides
"show only what has this tag" there is now "show everything except what has
this tag", for example every recipe but those tagged „backen“.

- Each tag filter has two click fields on the tag itself: the name (with) and a
  „−“ beside it (without, accessible name „Ohne „backen““).
- Switching a tag on one side takes it off the other.
- Several tags combine: all of the "with" tags, none of the "without" tags,
  then words and stars as before.
- The state is in the URL (`?tag=schnell&not=backen`), so it can be bookmarked
  and goes along to the search form and "Alle in der Küche zeigen".
- An excluded tag stays offered so it can be switched off again, even when no
  hit carries it any more. An excluded tag alone is a search of its own.

## Related

- `docs/design.md`, row „Tag filter“
