package cli

import (
	"fmt"
	"io"
	"strconv"

	"github.com/spf13/cobra"

	"yardr.dev/yardr/internal/store"
)

func (a *app) peerMailLimitCmd() *cobra.Command {
	var all bool
	var limit int
	cmd := &cobra.Command{
		Use: "mail-limit (<peer>=<n>... | <peer>... --limit <n> | --all --limit <n>)", Short: "Set how much mail several peer links take, in one write",
		Long: `Sets how much mail this yard takes from each of the named peers, or from all
of them (--all), within an hour: what yardr peer allow --mail-limit sets for
one link. Every link is changed in one write, or none: an unknown peer or a
number no link takes (1 to ` + strconv.Itoa(store.MaxPeerMailLimit) + `) changes nothing. It prints each
link's number before and after, and the command that puts the old numbers
back.

To take more is the operator's, and a crew member or a user proposes it on a
card for the operator (the line "R: peer mail-limit ..." of yardr bead ask
<id> -). The card is routine: it changes how often a peer is heard, not what the link carries,
whom it exposes or trusts. To take less is anyone's.

A link added now takes ` + strconv.Itoa(store.NewPeerMailLimit) + `. One added before that and never set
takes ` + strconv.Itoa(store.PeerMailLimit) + ` until this command or peer allow says otherwise. What was
refused over a limit is not recovered by raising it.`,
		Example: `  yardr peer mail-limit --all --limit 10000
  yardr peer mail-limit north south --limit 10000
  yardr peer mail-limit north=30 south=100`,
		RunE: func(c *cobra.Command, args []string) error {
			ctx := c.Context()
			if c.Flags().Changed("limit") && limit < 1 {
				return fmt.Errorf("--limit %d: a link takes 1 to %d mails an hour", limit, store.MaxPeerMailLimit)
			}
			ch, err := store.ParsePeerMailLimits(args, all, limit)
			if err != nil {
				return err
			}
			st, err := a.store(ctx)
			if err != nil {
				return err
			}
			changes, err := st.SetPeerMailLimits(ctx, ch, a.who())
			if err != nil {
				return err
			}
			return a.out(c.OutOrStdout(), changes, func(w io.Writer) {
				for _, line := range store.PeerMailSays(changes) {
					fmt.Fprintln(w, line)
				}
				if back := store.PeerMailBack(changes); back != "" {
					fmt.Fprintln(w, "take back: "+back)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "every peer of this yard")
	cmd.Flags().IntVar(&limit, "limit", 0, "mails and asks each named link takes in an hour")
	return cmd
}
