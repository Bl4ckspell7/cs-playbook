# cs-playbook

Store, share and practise Counter-Strike 2 utility lineups, positions and strats with your team. A self-hosted web app: a library per team, pixel-exact screenshots with an aim loupe, playbooks and tables for match day, live drawing on maps, and agent access through MCP.

> **Status:** early development. Nothing runs yet.

cs-playbook is not affiliated with or endorsed by Valve. Counter-Strike is a trademark of Valve Corporation.

## Licence

GPL-3.0, see [LICENSE](LICENSE).

The app uses [IBM Plex Sans and IBM Plex Mono](https://github.com/IBM/plex) under the SIL Open Font License 1.1 (see `web/src/lib/design/fonts/`). The cs-playbook logo is drawn from Plex glyphs.

Sign-up refuses passwords from [Pwdb-Public](https://github.com/ignis-sec/Pwdb-Public)'s list of the most used ones (MIT), as [SecLists](https://github.com/danielmiessler/SecLists) ships it (MIT); see `backend/internal/modules/identity/adapters/commonpw/`.
