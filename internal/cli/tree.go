package cli

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
)

// commandNode represents either a runnable command or an intermediate group.
// Groups are inferred from registry paths, so new apps need no parser changes.
type commandNode struct {
	path     []string
	app      string
	command  *Command
	children map[string]*commandNode
	aliases  []commandAlias
}

type commandAlias struct {
	path []string
	node *commandNode
}

func commandTree(commands []*Command) *commandNode {
	root := &commandNode{children: map[string]*commandNode{}}
	for _, c := range commands {
		node := root
		for i, part := range c.Path {
			if node.children[part] == nil {
				node.children[part] = &commandNode{path: c.Path[:i+1], app: c.App, children: map[string]*commandNode{}}
			}
			node = node.children[part]
		}
		node.command = c
		if c.Presentation != nil {
			published := strings.Fields(c.Contract().Command)
			if !slices.Equal(c.Path, published) {
				root.aliases = append(root.aliases, commandAlias{path: published, node: node})
			}
		}
	}
	return root
}

func (n *commandNode) choices() []string {
	names := make([]string, 0, len(n.children))
	for name := range n.children {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// groupSummaries describes each command group, keyed by its path. Every
// group of the registry needs an entry; TestEveryGroupHasSummary checks it.
var groupSummaries = map[string]string{
	"agentic":                         "Manage AI agent configuration changesets.",
	"agentic agent-changesets":        "Publish, resume, roll back or discard a changeset.",
	"auth":                            "Log in, check or end the access, and list local profiles.",
	"auth profiles":                   "Inspect local profiles.",
	"appointment":                     "Read the booking setup and availability, and manage bookings.",
	"appointment availability":        "Search the times that can be booked.",
	"appointment bookings":            "List, show, create, move, cancel and record bookings.",
	"appointment effective-weeks":     "Show the opening hours that apply in a week.",
	"appointment offering-categories": "List and show service categories.",
	"appointment offerings":           "List and show the services that can be booked.",
	"appointment resources":           "List and show staff and other bookable resources.",
	"appointment settings":            "Show the booking settings that apply.",
	"crm":                             "Manage CRM contacts, tasks and deals, and read sales pipelines.",
	"crm contact-duplicates":          "List, show and dismiss potential duplicate contacts.",
	"crm contact-external-events":     "List external events for a CRM contact.",
	"crm contact-link-conflicts":      "List and resolve customer account link conflicts.",
	"crm contact-merges":              "List, show and create contact merges.",
	"crm tasks":                       "List, show, create and manage CRM tasks.",
	"crm contact-tag-assignments":     "Add and remove CRM tags on contacts.",
	"crm contact-tags":                "List and create CRM tags.",
	"crm contact-tag-groups":          "List, create and update CRM tag groups.",
	"crm contact-outlet-shares":       "Share contacts with another outlet.",
	"crm contact-logs":                "List and create contact logs.",
	"crm contacts":                    "List, show, create and update CRM contacts, and unlink accounts.",
	"crm contact-snapshots":           "Read contact state for the CRM event feed.",
	"crm deals":                       "List, show, create and update CRM deals, including moving them between stages.",
	"crm deal-contacts":               "List the contacts linked to a CRM deal.",
	"crm deal-snapshots":              "Read deal state for the CRM event feed.",
	"crm events":                      "Subscribe to CRM events.",
	"crm sales-pipelines":             "List CRM sales pipelines and their stages.",
	"crm leads":                       "List, show, claim, update and convert CRM leads.",
	"crm field-definitions":           "Create, update, archive and unarchive CRM custom field definitions.",
	"crm field-schemas":               "Read the CRM custom field schema.",
	"crm segments":                    "List, show, create, update and delete CRM segments.",
	"crm segment-memberships":         "List, add and remove CRM segment members.",
	"crm segment-snapshots":           "List, show and create CRM segment snapshots.",
	"crm segment-snapshot-members":    "List the members of a CRM segment snapshot.",
	"organizations":                   "Read what applies to the organization.",
	"organizations opening-days":      "Show the organization's opening hours by date.",
	"outlets":                         "List and look up the outlets this access may read.",
	"outlets opening-days":            "Show an outlet's opening hours by date.",
	"skills":                          "Install or print the GatherDeal agent skill.",
	"storage":                         "Upload, download and read files.",
	"storage files":                   "Upload, download and read the state of files.",
	"whatsapp":                        "Manage WhatsApp agents, groups and messages.",
	"whatsapp agents":                 "List, create, pair, update and delete WhatsApp agents.",
	"whatsapp agents pairing":         "Check a WhatsApp agent's pairing.",
	"whatsapp broadcast-suppressions": "Manage numbers excluded from broadcasts.",
	"whatsapp broadcasts":             "Create, schedule and manage WhatsApp broadcasts.",
	"whatsapp broadcasts recipients":  "Manage recipients for a broadcast.",
	"whatsapp chat-messages":          "Read messages and poll for changes.",
	"whatsapp chats":                  "Read direct and group chats, members and messages.",
	"whatsapp chats members":          "List members of a WhatsApp group.",
	"whatsapp chats messages":         "List the messages of one WhatsApp conversation.",
	"whatsapp group-requests":         "Create groups, add members, rename groups and check results.",
	"whatsapp message-templates":      "Manage and preview WhatsApp message templates.",
	"whatsapp messages":               "List, show and send WhatsApp messages.",
}

func (n *commandNode) summary() string {
	if n.command != nil {
		return n.command.Summary
	}
	if s, ok := groupSummaries[strings.Join(n.path, " ")]; ok {
		return s
	}
	return "Commands: " + strings.Join(n.choices(), ", ") + "."
}

func (n *commandNode) resolve(args []string) (*commandNode, []string, error) {
	// Accept the full published path for commands presented at a different path.
	for _, alias := range n.aliases {
		if len(args) >= len(alias.path) && slices.Equal(args[:len(alias.path)], alias.path) {
			return alias.node, args[len(alias.path):], nil
		}
	}
	for len(args) > 0 && n.command == nil {
		part := args[0]
		if len(args) == 1 && (part == "--help" || part == "-h" || part == "-help") {
			return n, nil, nil
		}
		child := n.children[part]
		if child == nil {
			kind := "command"
			if len(n.path) == 0 {
				kind = "app or command"
			} else if len(n.path) == 1 && n.app != "" {
				kind = "resource"
			}
			return nil, nil, usageError("unknown %s %q; valid choices: %s", kind, part, strings.Join(n.choices(), ", "))
		}
		n, args = child, args[1:]
	}
	return n, args, nil
}

func writeGroupHelp(w io.Writer, n *commandNode) {
	var b strings.Builder
	name := "gatherdeal"
	if len(n.path) == 0 {
		b.WriteString("gatherdeal - read and manage your GatherDeal business data from the terminal or an AI agent.\n\n")
	} else {
		name += " " + strings.Join(n.path, " ")
		fmt.Fprintf(&b, "%s\n\n", n.summary())
	}
	fmt.Fprintf(&b, "Usage: %s <command> [flags]\n\nCommands:\n", name)
	for _, child := range n.choices() {
		fmt.Fprintf(&b, "  %-22s %s\n", child, n.children[child].summary())
	}
	b.WriteString("\nCommands usually print one JSON envelope on stdout. The CRM event subscription streams NDJSON.\n")
	fmt.Fprintf(&b, "Run `%s` for the machine-readable listing and exit codes.\n", strings.Join(append([]string{"gatherdeal", "commands"}, n.path...), " "))
	fmt.Fprint(w, b.String())
}
