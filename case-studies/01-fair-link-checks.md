# One slow website held up every other check

**In short:** a shared pool of workers got stuck behind a single website. Giving each site its own queue and a small limit let the rest move.

## The problem
Job adverts disappear without notice, so a background job keeps re-checking links and takes dead ones down. It works in sweeps of 200.

In one sweep, 172 of the 200 links belonged to the same site. That site limits how fast it can be called, so every worker ended up waiting on it. Links to other sites, which could have been checked at once, waited nearly six minutes.

## What I considered
- **More workers:** they would have queued behind the same site.
- **Calling the slow site faster:** it would have refused the requests, and it is impolite.
- **Skipping the busy site:** its dead adverts would stay up.

## What I did
- Links are grouped by site, and each site gets its own queue.
- At most two checks may wait on one site at a time.
- A sweep stops checking at 85% of its time, which leaves room to save results. Anything unfinished stays due and is picked up by the next sweep.
- Addresses that share one rate limit count as one site, even when each employer has its own subdomain.

## What I took from it
The number of workers was never the limit. What mattered was who was allowed to hold them.

**Try it:** [`samples/fairqueue`](../samples/fairqueue)
