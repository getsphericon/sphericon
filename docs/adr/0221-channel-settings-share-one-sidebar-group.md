---
status: accepted
build: done
---

# Channel settings share one sidebar group

> Superseded by [ADR 0297](0297-settings-group-provider-uses-by-task.md).

[ADR 0220](0220-the-settings-sidebar-is-flat-and-ordered-by-first-setup.md) gave each Channel a
direct settings link. As more Channels gain settings, a flat list takes up an extra row per Channel
on every settings page.

Channels sits between Team and Domains. Opening it reveals a link for each Channel with settings.
Entering a Channel page or its provider credentials expands the group. On other settings pages the
group starts collapsed. Domains has its own link because it covers both sending and tracking.
