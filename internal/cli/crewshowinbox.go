package cli

import (
	"context"
	"fmt"

	"yardr.dev/yardr/internal/store"
)

// crewShownInbox is the inbox crew show counts: the slice of user, and the
// unread of each conversation's. Both are nil where the caller may not read
// r's mail (store.ActReadMail), and the rest of the page is still shown.
func crewShownInbox(ctx context.Context, st store.API, r *store.CrewMember, user string) (*store.InboxPage, map[string]int, error) {
	if st.May(ctx, "", store.ActReadMail, store.Object{Kind: store.KindCrew, Name: r.Name, Does: "yardr crew show"}) != nil {
		return nil, nil, nil
	}
	inbox, err := st.InboxFor(ctx, r.Name, user, 0)
	if err != nil {
		return nil, nil, err
	}
	// Each conversation's slice, for the session lines; the line's own
	// count is the inbox read above when no --for.
	unread := map[string]int{}
	for _, u := range r.ConversationUsers() {
		page, err := st.InboxFor(ctx, r.Name, u, 0)
		if err != nil {
			return nil, nil, err
		}
		unread[u] = page.Total
	}
	return inbox, unread, nil
}

// sliceUnread ends a conversation's session line with its unread count.
func sliceUnread(unread map[string]int, user string) string {
	if unread == nil {
		return ""
	}
	return fmt.Sprintf(" · inbox %d unread", unread[user])
}

// inboxCount is crew show's word on the inbox.
func inboxCount(inbox *store.InboxPage, user string) string {
	switch {
	case inbox == nil:
		return "inbox not shown: it is another's mail"
	case user == "":
		return fmt.Sprintf("inbox %d unread", inbox.Total)
	}
	return fmt.Sprintf("inbox %d unread for %s", inbox.Total, user)
}
