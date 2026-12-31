# A clean-up job that failed every two seconds

**In short:** two database rules disagreed about which values were allowed. The newer one had been added without removing the older one.

## The problem
When a member's access to a conversation ends, their live connection has to be cut. Those requests sit in a table, and a worker marks old ones as `expired`.

Once messaging was switched on in production, that worker failed on every pass, every two seconds. Messages still worked, so only the logs showed it.

## Finding the cause
The code was right, and the newest database rule did allow `expired`. But an earlier migration had created an unnamed rule, and PostgreSQL had given it a name of its own. The later migration added a new rule beside it and never removed the old one.

PostgreSQL applies every rule, so the older, stricter one always won.

## What I did
- Wrote a migration that removes the outdated rule and keeps the newer one.
- Proved it both ways on a local database: the update failed before the migration and worked after it.
- Ran the test for the full life of an expired request.
- Deployed it and confirmed the failures had stopped.

## What I took from it
Name every database rule. An unnamed one is easy to forget, because nothing in the code mentions it.
