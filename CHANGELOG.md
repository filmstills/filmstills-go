# Changelog

## 0.1.1

API 1.9.0: who is in the shot.

- `Frame` takes `FrameOptions`: `Faces` adds `People`, where each face is, and `Names` also adds the actor and the character. Calls without options work as before. Names have a daily limit: past it `Person` is nil, `Named` is true and `PeopleNote` says so.
- New option `Actor` in `SearchOptions` and `FilmFramesOptions`: only shots with this actor, by name or slug. Only on Pro ×10, otherwise the API answers 403 `actor_filter_not_in_plan`.

## 0.1.0

First version: every method of API 1.8.2.
