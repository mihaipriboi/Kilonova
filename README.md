# Nerdvana Algo — a fork of Kilonova

This repository is a fork of [Kilonova](https://github.com/KiloProjects/Kilonova), the competitive programming platform built by [Alex Vasiluță](https://github.com/AlexVasiluta) and its contributors. All credit for the platform goes to them.

It runs **Nerdvana Algo**, a small, private instance used by Nerdvana for its own students' homework and practice contests. It is not the official platform and is not affiliated with or endorsed by kilonova.ro. Registration is closed; accounts are created by the teacher.

The source is published here as the AGPL-3.0 license requires for a modified version that is offered over a network.

## Changes from upstream

- Sandbox fixes for running isolate in an unprivileged LXC container: device nodes that LXC mounts separately are bound into the boxes, and runs killed by the memory cgroup are reported as memory limit exceeded.
- The site name comes from the `frontend.navbar.branding` flag, and a renamed instance shows "powered by Kilonova" next to it.
- The footer links this instance's source next to the upstream repository, and the contact address is a flag.
- An instance can supply its own terms and privacy policy as markdown in `$KN_DATA_DIR/legal/`.
- Admins can reset a user's password from the user's profile.

With default settings, every change leaves kilonova.ro's behaviour as it is.

## Upstream

- Official instance: [kilonova.ro](https://kilonova.ro)
- Upstream repository, issues and documentation: [KiloProjects/Kilonova](https://github.com/KiloProjects/Kilonova)

Please do not report problems with this fork upstream; open an issue here instead.

## License

Like Kilonova, this code is licensed under the [AGPL 3.0](https://www.gnu.org/licenses/agpl-3.0.en.html).
