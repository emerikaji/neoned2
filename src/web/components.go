package web

import (
	"net/url"
	"strconv"
	"strings"

	. "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

var (
	sectionClass            = "space-y-2"
	sectionHeaderClass      = "flex items-center justify-between"
	sectionTitleClass       = "uppercase font-bold text-slate-700"
	sectionTitleButtonClass = "text-xs font-medium text-slate-600"
	arrivalsFilterRowClass  = "flex flex-wrap items-center gap-1.5"
	placeholderClass        = "rounded-xl border border-slate-200 bg-white p-4 text-sm text-slate-500"
)

type View struct {
	StopID      string
	LineID      string
	DirectionID string
}

func (view View) ToString() string {
	params := url.Values{}
	if view.LineID != "" {
		params.Set("line", view.LineID)
	}
	if view.DirectionID != "" {
		params.Set("direction", view.DirectionID)
	}
	u := "/stops/" + view.StopID + "/arrivals"
	if enc := params.Encode(); enc != "" {
		return u + "?" + enc
	}
	return u
}

type Line struct {
	ID       string
	Selected bool
}

type Direction struct {
	ID           string
	Destinations []string
	Selected     bool
}

type Arrival struct {
	Line         string
	Direction    string
	Destination  string
	ExpectedTime string
	Countdown    string
}

func Arrivals(name string, currentView View, lines []Line, directions []Direction, arrivals []Arrival) Node {
	const ButtonBase = "rounded-lg border px-2.5 py-1 text-xs font-semibold transition"
	const ButtonSelected = "border-slate-900 bg-slate-900 text-white"
	const ButtonUnselected = "border-slate-200 bg-white text-slate-700 hover:bg-slate-50"

	return Div(
		Class("rounded-xl border border-slate-200 bg-white p-4 shadow-sm space-y-3"),
		Div(
			Class("flex items-center justify-between gap-2 border-b border-slate-100 pb-2"),
			H2(
				Class("text-base font-semibold text-slate-900"),
				Text(name),
			),
			Button(
				Class(sectionTitleButtonClass+" hover:text-slate-900"),
				Type("button"),
				Text("Refresh"),
				hx.Get(currentView.ToString()),
				hx.Target("#"+ArrivalsDivID),
				hx.Swap("innerHTML"),
			),
		),
		Div(
			Class(arrivalsFilterRowClass),
			Map(lines, func(line Line) Node {
				view := currentView

				if line.Selected {
					view.LineID = ""
					view.DirectionID = ""
				} else {
					view.LineID = line.ID
					view.DirectionID = ""
				}

				return Button(
					Classes{
						ButtonBase:       true,
						ButtonSelected:   line.Selected,
						ButtonUnselected: !line.Selected,
					},
					Type("button"),
					Text(line.ID),
					hx.Get(view.ToString()),
					hx.Target("#"+ArrivalsDivID),
					hx.Swap("innerHTML"),
				)
			})),
		If(len(directions) > 0, Div(
			Class(arrivalsFilterRowClass),
			Map(directions, func(direction Direction) Node {
				view := currentView

				if direction.Selected {
					view.DirectionID = ""
				} else {
					view.DirectionID = direction.ID
				}

				return Button(
					Classes{
						ButtonBase:       true,
						ButtonSelected:   direction.Selected,
						ButtonUnselected: !direction.Selected,
					},
					Type("button"),
					Text(strings.Join(direction.Destinations, " / ")),
					hx.Get(view.ToString()),
					hx.Target("#"+ArrivalsDivID),
					hx.Swap("innerHTML"),
				)
			}))),
		Div(
			Class("divide-y divide-slate-100"),
			Map(arrivals, func(arrival Arrival) Node {
				return Div(
					Class("flex items-center justify-between gap-3 py-2.5"),
					Div(
						Class("flex items-center gap-3 min-w-0"),
						Span(
							Class("inline-flex min-w-[2.5rem] items-center justify-center rounded-lg bg-slate-900 px-2 py-1 text-xs font-bold text-white"),
							Text(arrival.Line),
						),
						Div(
							Class("truncate text-sm font-medium text-slate-900"),
							Text(arrival.Destination),
						),
					),
					Div(
						Class("shrink-0 text-right"),
						Span(
							Class("rounded-md bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700"),
							Text(arrival.Countdown),
						),
					),
				)
			}),
		),
	)
}

type Stop struct {
	ID         string
	Name       string
	DistanceKm float64
}

func SearchResults(stops []Stop) Node {
	return Div(
		Class("space-y-2"),
		Map(stops, func(stop Stop) Node {
			return Button(
				Class("flex w-full items-center justify-between rounded-xl border border-slate-200 bg-white px-4 py-3 text-left transition hover:border-slate-300 hover:bg-slate-50"),
				Type("Button"),
				hx.Get(View{StopID: stop.ID}.ToString()),
				hx.Target("#"+ArrivalsDivID),
				hx.Swap("innerHTML"),
				Div(
					Class("font-medium text-slate-900"),
					Text(stop.Name),
				),
				If(stop.DistanceKm >= 0, Span(
					Class("rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700"),
					Text(strconv.FormatFloat(stop.DistanceKm, 'f', 2, 64)+" km"),
				)),
			)
		}),
	)
}

func PlaceholderDiv(text string) Node {
	return P(
		Class(placeholderClass),
		Text(text),
	)
}
