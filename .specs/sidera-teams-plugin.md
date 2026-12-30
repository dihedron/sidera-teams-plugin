# sidera-teams-plugin

- **Status:** Implemented, for 0.1.0
- **Builds on:** sidera's `.specs/sidera-serve-notices.md` §4 (plugins that bring channels), its threat model and its decision 3 (Microsoft Teams is the first plugin); sidera 0.25.0

What this repository adds to sidera's spec:

1. **The way in.** A webhook of Workflows (Power Automate), made from the template "Send webhook alerts to a channel" or "... to a chat". The connectors of Office 365 were retired in May 2026: their addresses are refused with an error that says so. The templates for people in an organization need a token of Microsoft Entra and are not supported.
2. **The setting.** One, `url`, which is a secret: the address holds a signature, and whoever has it can write to the channel. It has to start with `https://` and have no user in it. There is no list of hosts, as Microsoft has several and changes them.
3. **The card.** An Adaptive Card 1.4: the subject, with a colour for the event, the text of the notice, and a button that opens the page. The text is in `RichTextBlock`s: a `TextBlock` reads Markdown, in which a name could be a link. At most 11 lines of 300 characters, so that the message stays below the 28 KB of Teams; sidera's are much shorter.
4. **The answer.** 2xx is a success; 401 and 403 are `permission`; 404 and 410 `not_found`; 408, 429 and 5xx `unavailable`; the rest `invalid_argument`. Workflows answers 202 before the message is in the channel, and the plugin cannot see what happens then.
5. **Errors** have the status and never the address, nor the text of the answer, which may repeat it. The error of Go's HTTP client has the address in front: only its cause is kept.
6. **No redirects**, and no try after the first: sidera tries again for a day.
7. **Tests.** Through `sdktest.Channel` and `sdktest.ChannelFails`, against a server in the test. A test against Teams itself needs a tenant, and is done by hand.
