# Alerts people will not learn to ignore

**In short:** I built a small watcher that reports a failed service on Slack, and spent most of the effort on when it should stay quiet.

## The problem
If one of the services stopped, nobody was told. The obvious fix, a message each time something stops, creates a new problem: every deployment stops things on purpose, and a crash loop would send hundreds of messages.

## The rules I settled on

| Situation | What happens |
| --- | --- |
| Stopped, missing or unhealthy | Report after one minute, so a normal deployment stays quiet |
| Crashed | Report at once |
| Crashing again and again | One message, not one per crash |
| Back after a crash | Report only after three steady minutes |
| One-off jobs that finish | Ignore them |
| Slack is unreachable | Keep the alert and try again |

## Design choices
- **It runs on its own.** If it lived inside the API, it could not report that the API was down.
- **Deciding is separate from doing.** One part takes a list of services and a time, and returns what to say. It touches no network and no clock, so every rule in the table can be tested in milliseconds.
- **It only keeps what it needs.** The system it reads from also exposes settings that contain secrets. The watcher never stores them or repeats them in an error, and a test checks that.
- **It knows its limits.** It cannot report that its own server is down, so a separate alarm outside the server does that.

## Checking it worked
Beyond the unit tests, I ran it against real throwaway containers: one stopped by hand, one crashing in a loop and one that finished normally. The first two were reported and the third was ignored.

**Try it:** [`samples/containeralerts`](../samples/containeralerts)
