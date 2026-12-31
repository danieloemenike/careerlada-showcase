# Live pages crashed, but never on my computer

**In short:** the website's server bundle had grown to 56 MB on a platform that allows 128 MB of memory in total. I cut it to 26 MB and added a test that keeps the courses out of it.

## The problem
After a release that added interactive courses, some live pages failed with a "resource limits exceeded" error. Everything worked locally.

## Finding the cause
There were two causes, and either could have hidden the other:

1. The hosting plan allowed very little processing time per request.
2. The server bundle contained every course lesson. The platform keeps the whole bundle in memory, and its 128 MB limit is the same on every plan.

Upgrading fixed the first. No amount of money would have fixed the second.

## What I did
- Lessons only ever run in the browser, so the build now leaves them out of the server's copy.
- An automated test covers that rule, so a later change cannot quietly bring them back.
- Checking the size of the server build is now part of adding large content.

## What I took from it
A development machine hides limits that production enforces. When something fails only when live, I now compare the two environments' limits first, before reading the code.
