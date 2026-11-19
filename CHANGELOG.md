# Changelog

Changes people running DockVMap will notice, newest first. Upgrade notes call out anything to do before or after upgrading.

## v1.15.0 (unreleased)

- **Container page**: click a container on a host's page, or under Running on in Image details, to open its page. It shows the container's state, restart policy and count, ports, image, virtual image and version, the redeploy command, and the other containers in its stack.
- **Start, stop and restart containers**: set `DOCKVMAP_AGENT_ALLOW_CONTROL: "true"` on an agent to control its containers from the container page. It's off by default and only the agent's own setting turns it on; the host's page shows "control on" for agents that allow it. Stop and Restart ask first, and every action is in the audit log as `CONTAINER_STARTED`, `CONTAINER_STOPPED` or `CONTAINER_RESTARTED`, and in the agent's log. See "Container control" in the README.
- **Agents report restart policy and count**, read from the same `docker inspect` as before.
- **Docs**: the README lists the Docker API calls the agent makes, for anyone who puts a proxy in front of the Docker socket.
- **Plainer wording**: clearer messages across the UI, the dashboard summary line gives counts, and host pairing is always called pairing.

**Upgrade note:** this release migrates the database (migration 040). Run `dockvmap -backup <path>` before upgrading. Agents older than v1.15.0 keep working; update them to see restart policy and count, and to turn on container control. Tag email subjects now start with `DockVMap:` instead of `dockvmap:`; update mail filters that match the old prefix.

## v1.14.0 (2026-11-18)

- **Replication and follower mode**: run a second DockVMap as a read-only follower of the primary, as a failover standby (with a floating IP moved by keepalived) or as a mirror at another site. The follower connects out to the primary's replication port, keeps a copy of virtual images, groups, pins, registries with their logins and proxy token hashes, and copies every image pushed to the internal registry, all platforms, checked against their digests. Changes arrive within about a second, and a follower that was down catches up when it starts. A follower has no web UI; it serves pulls, and clients can use it as a read replica while the primary is up. Pulls it serves are reported back, so the primary's pull tracking stays accurate. Turn it on with `replication.enabled` on the primary, with `replication.allowed_ips` to accept only your followers' addresses, and `follower.enabled` on the follower; tokens are on the primary's new System › Replication page, with a ready follower config. See "Replication and follower mode" in the README.
- **Follower safety**: a follower refuses every push, and stops instead of following a primary that was restored from an older backup, or that belongs to another cluster, until you run `dockvmap -resync` on it. Deletes are applied only when the primary recorded them. A follower whose setup differs from its primary's (virtual tag, proxy auth, TLS, internal registry, registry deletes) stops and names the setting.
- **Follower reconcile**: the daily reconcile also copies layers missing from images the follower already has, like one removed by garbage collection while it was copying, and reports the tags the primary doesn't have as `extraTags` in `/health/ready`, without deleting them. `dockvmap -resync` also removes those tags, unless the primary's registry is empty.
- **Followers on the primary**: System › Replication lists every follower that ever connected, with what it's doing (in sync, copying, failing to copy, not ready to take over, stopped) and how to fix it. Followers show by their IP until you name them; click one to name it, see its details, or remove a retired one. A follower that stops connecting stays listed as not connected, and the dashboard's Problems card shows followers that are gone, stopped, or failing to copy.
- **Readiness check**: `GET /health/ready` answers `200` or `503` with JSON details on every DockVMap, for keepalived and other health checks: database and registry checks, and on a follower its sync state, versions, last contact and pending copies.
- **Move a virtual tag right after a push**: a tag just pushed to the internal registry can be picked at once, so a build script can push and move the virtual tag without waiting for the tag check.
- **Fixed**: when the internal registry container starts up to 30 seconds after DockVMap, as it can when Docker restarts, DockVMap waits for it instead of logging a warning and listing it under Problems.

**Upgrade note:** this release migrates the database (migrations 037 to 039). Run `dockvmap -backup <path>` before upgrading. Nothing changes until you turn on `replication.enabled` or `follower.enabled`. Upgrade followers before their primary. On a primary, back up `replication.pem` with the database.

## v1.13.0 (2026-11-07)

- **Safer web API**: requests that change data must carry the `X-DockVMap` header, which the web UI sends. A page on another site, or on another app under the same domain, can no longer make changes with your login. It works the same on localhost, a LAN address, behind a reverse proxy, and over HTTP or HTTPS.
- **Audit log details**: a Details column shows the image and its old and new tag, the host, token, registry or pushed `repository:tag`, and opening an entry lists its data as plain rows instead of JSON.
- **Tag check failures in one line**: System › Tasks shows "2 of 42 images failed their tag check" with a link to Failures, instead of every image's raw error. `-refresh-tags` prints the same summary, with each failure in the log. While a task runs, the Tasks list updates live and shows the result when it finishes.
- **Tag activity shows a new upgrade once**: the page and an image's Upstream tag activity no longer list "Tag added" next to "Upgrade available" for the same tag, like the dashboard. Filtering by "Tag added" still lists every added tag.
- **Clearer ages**: container ages and task schedules show the largest unit and the next one, so "6d 4s" is now "6d". Counts of 1,000 or more get a thousands separator everywhere.

**Upgrade note:** scripts that call DockVMap's web API (`/api/...`) with POST, PUT or DELETE must add the header `X-DockVMap: 1`. Reading with GET is unchanged, and `docker pull`/`push` through the proxy is not affected.

## v1.12.2 (2026-11-07)

- **Problems shows what still fails**: a failed tag check leaves the dashboard's Problems card once that image checks fine again, so a short DNS or network outage no longer fills it for 30 days. System › Failures still keeps every failure.
- **DNS failures in plain words**: a tag check whose DNS server didn't answer now reads "ghcr.io couldn't be looked up. Check the DNS server." instead of the raw Go error.
- **Dashboard**: To redeploy and Updates available have the same height when side by side.
- **Virtual Images**: the copy pull command button is gone from the list; copy it from the image's page.
- **Copy buttons**: every copy next to a command or token box looks and works the same, with a tooltip saying what it copies; the compose file in Connect host now has the same bordered button.

## v1.12.1 (2026-11-07)

- **Dashboard**: To redeploy and Updates available share the first row, and Problems has a full-width row of its own below them, so each card has room for its rows: a stack's Copy command sits next to its containers, and a failure fits on one line.

## v1.12.0 (2026-11-07)

- **Dashboard layout**: a summary line at the top says what needs attention. Below it, Needs attention comes first as three cards with their counts: To redeploy, Updates available and Problems, which now also lists hosts that are offline, can't read Docker or never connected. The overview is three tiles (Virtual images, Hosts online, which now counts only hosts, and Tag checks), and every number appears once on the page: the Updates, Failed checks and Image pulls tiles are gone, since the cards and Proxy activity already show them.
- **Redeploy commands per stack**: the dashboard's To redeploy card lists the containers that need a redeploy, grouped by stack, with one command per stack that pulls and recreates just those containers (its tooltip shows the command and what it does). A host's page shows the same list for that host when it has something to redeploy. Containers started without Compose, or reported by an agent older than v1.11.0, are listed without a command.
- **Fewer status labels**: a container on the current version shows no status; one that doesn't shows "Needs a redeploy to run 8.0.3". Virtual Images replaces the Deployed column with Containers ("2 of 5 to redeploy", or "4 containers"), and Hosts drops the column, showing "3 to redeploy" under the container count only when it applies. The uppercase Outdated, Pulled, not recreated and "N behind" badges are gone.
- **Newer tag and Groups**: "1.28.1 available" and "Blocked" are a dot with text instead of a badge, with a tooltip that says where to change the tag; an image or group with no newer tag shows nothing instead of "Latest", and Pinned is grey text.
- **Failures in plain words**: on the dashboard's Problems card and System › Failures, a failure with a common cause now reads like "myapp: registry.example.com couldn't be found. Check its address." or "Email not sent: the SMTP server 192.0.2.25:587 didn't answer." The raw error shows on hover on the dashboard and shown under the message on System › Failures.
- **Less repetition**: Virtual Images drops the Last checked column, which showed the same time on every row (the time stays on Image details and the Tag checks tile). The dashboard's Recent tag activity shows a new tag once, as "v1.121.0 available", instead of a "Tag added" and an "Upgrade available" row; the Tag activity page keeps both events.
- **Fewer badges elsewhere**: the Hosts list shows crashed and unhealthy containers as "● 1 crashed" and "● 2 unhealthy", on the same line as "3 to redeploy". Registries lists connection options as plain text ("Plain HTTP · Self-signed certificate"). Profile marks your own session "This session" instead of a blue badge, and the Updates page labels a group "Group of 2 images".

**Upgrade note:** nothing to do. There are no database, config or agent changes; agents older than v1.11.0 keep working, without the redeploy commands.

## v1.11.0 (2026-11-05)

- **Browse a registry**: a Browse icon on Registries opens the repositories and tags of any registry that lists them, shows which repositories have no virtual image yet, and starts Add virtual image with the repository and tag filled in. DockVMap checks which registries list their repositories, so Docker Hub and GHCR have no Browse icon. See "Browse a registry" in the README.
- **Virtual images per registry**: Registries shows how many virtual images use each registry, and the number opens Virtual Images filtered by that registry. Virtual Images has a Registry filter. A registry still in use links to its virtual images and can't be deleted until they're gone.
- **Failing checks per registry**: a registry whose virtual images fail their tag checks gets the same failed-check icon on Registries as on Virtual Images and Groups, with the count in its tooltip, so an expired login points at the registry instead of only at each image.
- **Tidier Registries list**: the internal registry comes first, then the rest by name. Authentication shows the username, or None, in place of the separate Username column and badge.
- **Repository suggestions**: New virtual image now suggests repositories for every registry that lists them, not only the internal registry.
- **Registries**: the "anyone can push" warning no longer shows on the Registries list; it stays in the log and on Proxy Tokens.
- **Tag list for virtual images**: `GET /v2/<virtual image>/tags/list` answers the virtual tag instead of `404`, so tools that list tags work with virtual images, and tools that track the digest of `myapp:current` see DockVMap move the tag. A virtual image built on its own repository in the internal registry (`myapp` on `myapp`) lists the registry's real tags.
- **Clearer Virtual Images columns**: Update is now **Newer tag** ("1.43.7 available", or Latest) and Deployed shows "2 behind", or Current, so a row no longer says "update" twice with two meanings. Hosts and Running on use the same "behind" and "current" wording.
- **Outdated for re-pushed tags**: a container running a real name from the internal registry, like `…:5000/team/web:latest`, now shows Up to date, **Outdated** once a new image is pushed to that tag, or Pulled, not recreated, and counts in the Hosts page and dashboard "behind" numbers. A push through DockVMap shows within one host check.
- **Behind on hosts**: a new dashboard card under Needs attention lists the containers that need a redeploy, with the host, the stack and the command to copy, so the dashboard no longer says everything is up to date while hosts are behind. The Updates card's empty state now says "No newer tags", and the Hosts tile says "4 behind".
- **Redeploy command**: an Outdated or Pulled, not recreated container gets a copy icon with the command that fixes it, in Running on, Host details and the dashboard, like `cd /srv/shop && docker compose pull web && docker compose up -d web`. The agent now also reports the compose folder of each container (its `com.docker.compose.project.working_dir` label); agents older than v1.11.0 keep working, without the icon.
- **Push IP allowlist**: `internal_registry.push_allowed_ips` limits pushes and deletes to your build hosts, without tokens on every host. Other addresses get `403` naming the refused address; pulls aren't affected. With `proxy_auth` on, a push needs an allowed address and a token with Can push. System → Status shows the list, and the "anyone can push" warning goes once it's set.
- **Proxy**: with the internal registry off, a pull of a malformed repository name (uppercase letters, for example) now gets `400 NAME_INVALID` instead of `404`, the same answer as with it on. Valid pulls are unchanged.
- **Fixed**: an active filter (Status, Group, Registry) keeps its dropdown arrow.
- **Fixed**: `trusted_proxies` and `login_rate_limit.bypass_ips` now match an IPv4 address that a reverse proxy writes in IPv6 form (`::ffff:10.0.0.5`).
- **Internal registry docs**: the sample and README use `registry:3`, with its garbage-collect path and `--delete-untagged` (checked safe for multi-arch images on 3.1.2), and explain how to keep DockVMap's own image in the internal registry without DockVMap needing itself to start.
- **Host details**: each container pulled through DockVMap shows its version (Up to date, Outdated, Pulled, not recreated) under the image instead of a warning icon you had to hover, so it reads on phones too. The Show filter's Outdated is now **Behind**, since it also lists pulled, not recreated containers.
- **Clearer labels**: the header and the Updates page show "No newer tags" instead of "All caught up", which also read as "nothing to do" while hosts were behind. Proxy Tokens has an Access column ("Pull" or "Pull and push") while the internal registry is on, instead of a Can push badge, and the internal registry is marked "Internal registry" under its name instead of a badge. The current tag on Image details is no longer blue, since blue means a link. Clicking a Running on row opens its host, as on the dashboard. Browsing a registry that doesn't answer now says to check that it's running and its login.
- **Audit log**: entries made by DockVMap itself, like the internal registry changes at startup, show System in the User column instead of a dash, as in the entry's details.

**Upgrade note:** this release migrates the database (migration 036). Run `dockvmap -backup <path>` before upgrading. Update the agents to get the redeploy command.

## v1.10.0 (2026-11-05)

- **Internal registry**: run the official `registry:2` next to DockVMap, with only DockVMap exposed, and push and pull every image through one address. Names that aren't virtual images pass straight through to the registry; virtual tags work as before. Turn it on with `internal_registry.enabled`; `compose.registry.sample.yaml` is a ready stack. At startup DockVMap adds the registry on the Registries page (marked Internal), or takes over an existing entry with that address, so virtual images on it keep working. A new tag pushed to a repository shows as an update within seconds, and every pushed tag and deleted manifest is in the audit log with the token that made the change. A virtual image built on a repository of the same name (`myapp` on `myapp`) still takes pushes to that repository. See "Internal registry" in the README.
- **Internal registry over TLS**: `internal_registry.tls` puts DockVMap in front of a registry that already serves TLS, so you can take over an existing registry without changing it or the clients that use it directly. See "Keeping an existing registry as it is" in the README.
- **Can push on proxy tokens**: with `proxy_auth` on, pushes need a token with Can push, chosen when you create it (the option shows while the internal registry is on). Hosts keep pull-only tokens. With `proxy_auth` off, pushes are open, and DockVMap warns about it in the log, on Proxy Tokens and on Registries.
- **Real client address in the proxy**: `trusted_proxies` now also applies to the registry proxy, so the access log (`client_ip`) and the push audit show the real client behind a reverse proxy.
- **Repository suggestions**: New virtual image suggests the repositories already in the internal registry.
- **Clearer errors**: a virtual image whose tag was removed from its registry shows "tag v1 no longer exists in the registry; pick another tag" on the image and in Recent issues, instead of a failed digest lookup. A pull through a registry that doesn't answer gets an error naming that registry instead of a plain "bad gateway".
- **Fixed**: a container pulled after its tag was republished upstream, for example a rebuilt `v1.9.0`, no longer shows as Outdated until the next tag check. When a pull through DockVMap gets a newer digest for an image's tag, DockVMap now uses that digest right away.
- **Fixed**: when DockVMap can't start, for example because a port is already in use, it exits with an error code, so `restart: on-failure` and systemd restart it, and the log shows only the cause instead of an error for every background job.

**Upgrade note:** this release migrates the database (migration 035). Run `dockvmap -backup <path>` before upgrading. Existing proxy tokens can't push; create a token with Can push for anything that pushes through DockVMap. Nothing changes until you turn on `internal_registry.enabled`.

## v1.9.0 (2026-11-04)

- **Hosts**: see the containers on each of your Docker hosts. Add a host with its address on the new Hosts page and run the DockVMap agent on it (`ghcr.io/septi0/dockvmap-agent`, sample in `compose.agent.sample.yaml`). DockVMap connects to the agent on port 9002 and pairs with it on its first check, so hosts never need a route back to DockVMap and there are no tokens to copy. The agent only reads from Docker. Each host shows whether it's online, its containers with state, health, stack, image and published ports, and which containers pulled through DockVMap are up to date, outdated, or pulled but not recreated. DockVMap checks every host every 30 seconds (`agents_poll_interval`), and opening a host checks it right away. See "Hosts and the agent" in the README.
- **Running on**: Image details lists the containers running that image on every host, with what needs attention first, and how many are up to date.
- **Deployed column**: the Virtual Images and Hosts lists show how many containers run the current version, like "5/8", once hosts report containers pulled through DockVMap. Numbers update automatically, and hosts that are offline or can't read Docker are counted separately.
- **Crashed containers**: the Hosts list flags containers that keep restarting or crashed in the last 7 days. A host that goes offline, or can't read Docker, keeps showing its last known containers.
- **Lighter Image details**: the pull command and the Tag history and Upstream tag activity buttons sit under the image name, the rest is split into Version and Activity, repeated rows are gone, and the Danger zone is more compact. With `proxy_public_host` on port 443, pull commands leave out `:443`.
- **Hosts on the dashboard**: a tile with how many hosts are online, how many need attention, and how many containers are outdated. Every dashboard tile now opens the matching page (Image pulls opens Virtual Images sorted by last pull, Tag checks opens System > Tasks), and the tiles sit 3 per row on smaller screens.
- **Consistent lists**: rows with something to open are clickable, and row actions are icons with a tooltip. Registries rows open the edit window, with Delete inside it. Sessions and System > Tasks use an icon too, and the Groups review link is an up arrow. On Groups, the failed check icon sits next to the name and the copy button is gone. Sortable column headers show their arrows on hover or when sorted. Blue text is now only for links: tags and group member names in lists are plain text, and status badges are never links.
- **Small UI fixes**: the Update badge on Virtual Images shows the tag as it is ("v1.2.0", not "V1.2.0"), and image paths wrap at `/` and `.` instead of mid-word. Host details shows proxied images as `name:tag`, with the full reference on hover. Proxy Tokens shows when a token was created like "10d ago". Tag history no longer offers Roll back to the tag you're already on.
- **Tables on phones**: words in table cells no longer break in the middle ("Usernam/e", "v3.2./3"). Registries hides Username and Options on phones, both still in the edit dialog, and long registry hosts and failure messages wrap where needed.
- **Recent issues without repeats**: the dashboard shows each failure once, with how many times it happened, like "5h ago · 6 times", so a check that fails every day no longer pushes other problems off the card. System > Failures still lists every occurrence.
- **Roll back**: Tag history and the notice after a tag change both say Roll back, instead of Restore and Revert.
- **Fixed**: Last pulled now updates for Docker hosts that use the containerd image store (the default on new installs). They fetch everything through blob requests and never asked for a manifest, so their pulls were not recorded. A pull that downloads nothing new is still not counted.
- **Removed**: Image details no longer shows when a client last checked for a newer version.
- **Task times on one line**: System > Tasks shows "Last run" like "52m ago" on one line on wider screens.

**Upgrade note:** this release migrates the database and can't be rolled back without a restore. Run `dockvmap -backup <path>` before upgrading. Set `proxy_public_host` if you haven't, so containers are matched to virtual images by the address clients pull from. DockVMap now also keeps `agent_client.pem` in its data folder; back it up with the database. If you ran `v1.9.0-rc.1`, its hosts are removed: add them again with their address and replace the agents with the new compose file.

## v1.8.0 (2026-11-01)

- **Digest tracking**: every tag check now also looks up the digest behind each image's current tag, with one lightweight request per image that doesn't count against Docker Hub's pull limit. A tag change looks up the new digest within seconds. Image details shows the digest and when it was first seen, so a tag republished under the same name is visible. Lookup failures appear in System > Failures as "Digest lookup" and never fail the tag check.
- **Fixed**: on the Registries and Proxy Tokens tables, the line under each row no longer breaks at the edit and delete buttons.

**Upgrade note:** this release migrates the database and can't be rolled back without a restore. Run `dockvmap -backup <path>` before upgrading. Digests show as Unknown until the first tag check after the upgrade, or until you refresh an image.

## v1.7.1 (2026-11-01)

- **Stale proxy tokens**: on the Proxy Tokens page, a token not used in over 90 days gets a warning under its Last used time, so forgotten tokens are easy to spot and delete.

## v1.7.0 (2026-10-31)

- **Sorting on Virtual Images**: click the Name, Last checked, Last pulled or Update column header to sort; click again to reverse, and a third time to go back to the usual order. The sort is kept when you open an image and come back, and in shared links. Without a chosen sort, the list keeps its usual order.
- **Group pull status**: the Groups page and an image's Group row warn when some members haven't been pulled on the group's current tag yet, for example "4 of 6 pulled on v2.7", and name the missing images.

## v1.6.1 (2026-10-31)

- **Tidier Virtual Images list**: the registry and repository now show as one line under the image name instead of two columns, and Last checked shows a relative time like Last pulled, with the exact date on hover.
- **Up to date is plain text**: on Virtual Images and Groups, only states that need attention (an update, Pinned, a blocked group) keep a colored label, so they stand out.
- **Quieter copy buttons**: on Virtual Images and Groups, the copy button is dimmed until you hover or focus its row. Touch screens always show it in full.

## v1.6.0 (2026-10-31)

- **Last pulled**: Image details and the Virtual Images list show when each image was last pulled through the proxy, and which real tag clients got. After a tag change, Image details warns until a client pulls the new one, and notes when a client last checked without downloading.
- **Proxy token last used**: the Proxy Tokens page shows when each token last authenticated a pull, while proxy authentication is enabled.

**Upgrade note:** this release migrates the database and can't be rolled back without a restore. Run `dockvmap -backup <path>` before upgrading. Pulls are tracked from the upgrade on, so images and tokens show nothing until their first pull after it.

## v1.5.0 (2026-10-31)

- **Digest emails**: each scheduled tag check now sends at most two emails: one listing available updates, and one listing new and removed tags. A group appears as one line, and emails go out once the check has finished.
- **Upstream page link** on Image details and Updates, for Docker Hub, GHCR and Quay images.
- **Copy from the lists**: copy a pull command from Virtual Images, or all of a group's image references from Groups.
- **Revert on Image details**: undo a tag change right after making it. On a grouped image this reverts the whole group.
- **Refreshing an image no longer asks for confirmation.** "Refresh all tags" still does.
- **Copy buttons now work over plain HTTP**, not just HTTPS.

**Upgrade note:** email subjects have changed, for example from `dockvmap: Upgrade available for nginx` to `dockvmap: 3 updates available`. Mail filters matching the old subjects need updating. Webhooks are unchanged and still fire once per image.

## v1.4.0 (2026-10-31)

- **Image groups**: keep images that release together on one version. Changing the tag of one member changes all of them, or none. New Groups page, with group labels and filters on Virtual Images.
- **Tag search** in the Change tag modal, the create wizard and the group modal, for lists of 12 or more tags.
- **Tag age**: see when a tag was first seen, on Updates and in the Change tag modal.
- **Create and add another** in the create wizard, keeping the registry and namespace.
- **Pre-releases are greyed out** in the Change tag modal.
- **Phone layout**: slide-out menu, and no sideways scrolling.

**Upgrade note:** this release migrates the database and can't be rolled back without a restore. Run `dockvmap -backup <path>` before upgrading.
