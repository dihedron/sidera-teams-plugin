// Package teams is the plugin: the kind of channel teams, which sends the
// notices of "sidera serve" to Microsoft Teams (.specs/sidera-teams-plugin.md).
package teams

import (
	"github.com/dihedron/sidera-teams-plugin/pkg/metadata"
	"github.com/dihedron/sidera/pkg/sdk"
)

// Plugin is the plugin that a worker of "sidera serve" starts.
func Plugin() *sdk.Plugin {
	return &sdk.Plugin{
		Name:    "teams",
		Version: metadata.VersionMajor + "." + metadata.VersionMinor + "." + metadata.VersionPatch,
		Sidera:  "[0.25.0,)",
		Doc:     "Sends the notices of sidera serve to Microsoft Teams.",
		Channels: []sdk.Channel{sdk.ChannelOf[settings]{
			Kind: "teams", Doc: "A channel or a chat of Microsoft Teams, through a webhook of its Workflows", Send: send,
		}},
	}
}
