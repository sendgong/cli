package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"slices"
	"strings"
	"text/tabwriter"

	nm "github.com/sendgong/sendgong-go"
)

// sendgong balance: what each channel can spend now
// (GET /v1/account/balances, account:read). Credit belongs to a channel, so
// the total is a sum to read, not one pot to spend from.

func balance(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "balance", "[--json]")
	asJSON := fs.Bool("json", false, "print the API's answer as JSON")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return usageError{"unexpected " + fs.Arg(0)}
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	res, err := c.Account.Balances(ctx)
	if errors.Is(err, nm.ErrConflict) {
		return errors.New("this workspace still has shared billing, with no balance per channel: see Billing in the portal")
	}
	if err != nil {
		return err
	}
	items := []nm.ChannelBalanceResponse{}
	if res.Items != nil {
		items = *res.Items
	}
	if *asJSON {
		return printJSON(d.Stdout, map[string]any{"mode": firstOf(s.env(), "unknown"), "items": items})
	}
	return printBalances(d.Stdout, items, firstOf(s.env(), "unknown"))
}

func printBalances(w io.Writer, items []nm.ChannelBalanceResponse, mode string) error {
	if len(items) == 0 {
		_, err := fmt.Fprintf(w, "No channel balances yet (%s mode).\n", mode)
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CHANNEL\tAVAILABLE\tHELD\tOWED\tBUNDLE LEFT\tSTATE")
	totals := map[string]*big.Rat{}
	for _, b := range items {
		state := "ok"
		if b.Blocked {
			state = "blocked"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", b.Channel, minorText(b.AvailableMinorDecimal, b.Currency), minorText(b.HeldMinorDecimal, b.Currency), minorText(b.DebtMinorDecimal, b.Currency), bundleLeft(b.Usage), state)
		if r, ok := new(big.Rat).SetString(b.AvailableMinorDecimal); ok {
			if totals[b.Currency] == nil {
				totals[b.Currency] = new(big.Rat)
			}
			totals[b.Currency].Add(totals[b.Currency], r)
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	parts := []string{}
	for _, cur := range slices.Sorted(maps.Keys(totals)) {
		parts = append(parts, ratText(totals[cur], cur))
	}
	_, err := fmt.Fprintf(w, "\nTotal available: %s (%s mode). Each channel spends only its own credit.\n", strings.Join(parts, ", "), mode)
	return err
}

// minorText shows a decimal amount of minor units in major units, e.g.
// "1234.5" GHS is "GHS 12.345": exact, never rounded through a float.
func minorText(minor, currency string) string {
	r, ok := new(big.Rat).SetString(strings.TrimSpace(minor))
	if !ok {
		return firstOf(minor, "-")
	}
	return ratText(r, currency)
}

func ratText(minor *big.Rat, currency string) string {
	major := new(big.Rat).Quo(minor, big.NewRat(100, 1))
	s := major.FloatString(2)
	if exact, _ := new(big.Rat).SetString(s); exact.Cmp(major) != 0 {
		s = strings.TrimRight(major.FloatString(6), "0")
	}
	return strings.TrimSpace(currency + " " + s)
}

// bundleLeft sums the units left in the channel's bundles ("-" for none).
func bundleLeft(usage *[]nm.UsageBalanceResponse) string {
	if usage == nil || len(*usage) == 0 {
		return "-"
	}
	sum := new(big.Rat)
	for _, u := range *usage {
		if r, ok := new(big.Rat).SetString(u.RemainingDecimal); ok {
			sum.Add(sum, r)
		}
	}
	if sum.IsInt() {
		return sum.Num().String()
	}
	return sum.FloatString(2)
}

// printJSON writes v for scripts: indented, one document, newline-ended.
func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
