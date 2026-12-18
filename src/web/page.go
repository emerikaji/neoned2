package web

import (
	. "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

const (
	InputID       = "stop-search"
	SearchDivID   = "result-stops"
	ArrivalsDivID = "stop-arrivals"
	NearbyDivID   = "nearby-stops"
)

func page() []Node {
	return []Node{
		Class("min-h-screen antialiased text-slate-950 bg-slate-50"),
		Main(
			Class("mx-auto max-w-2xl space-y-4 py-4"),
			headerNeoned(),
			sectionSearch(),
			sectionArrivals(),
			sectionNearby(),
		),
	}
}

func headerNeoned() Node {
	return Header(
		Class(sectionHeaderClass),
		Div(
			H1(
				Class("font-bold text-xl"),
				Text("Neoned"),
			),
			P(
				Class("text-slate-500"),
				Text("Nantes stops & live departures"),
			),
		),
	)
}

func sectionSearch() Node {
	return Section(
		Class(sectionClass),
		Label(
			Class(sectionTitleClass),
			For(InputID),
			Text("Search stops"),
		),
		Input(
			Class("w-full focus:outline-none border rounded-xl text-sm p-2 bg-white text-slate-700 placeholder-slate-500"),
			ID(InputID),
			Name("q"),
			Type("search"),
			Placeholder("Search by stop name (e.g. Commerce, St-Pierre)..."),
			hx.Get("/stops/search"),
			hx.Trigger("input changed delay:250ms, search"),
			hx.Target("#"+SearchDivID),
			hx.Swap("innerHTML"),
		),
		Div(ID(SearchDivID)),
	)
}

func sectionArrivals() Node {
	return Section(
		Class(sectionClass),
		Div(
			Class(sectionHeaderClass),
			H2(
				Class(sectionTitleClass),
				Text("Departures"),
			),
			Button(
				Class(sectionTitleButtonClass+" hover:text-red-900"),
				Type("button"),
				Text("Close"),
				hx.Get("/stops/none"),
				hx.Target("#"+ArrivalsDivID),
				hx.Swap("innerHTML"),
			),
		),
		Div(
			ID(ArrivalsDivID),
			hx.On("htmx:after-swap", "document.getElementById('"+InputID+"').value = ''; document.getElementById('"+SearchDivID+"').innerHTML = ''"),
			PlaceholderDiv("Select a stop to view departures."),
		),
	)
}

func sectionNearby() Node {
	return Section(
		Class(sectionClass),
		Div(
			Class(sectionHeaderClass),
			H2(
				Class(sectionTitleClass),
				Text("Closest stops"),
			),
			Button(
				Class(sectionTitleButtonClass+" hover:text-yellow-900"),
				Type("button"),
				Text("Refresh"),
				Attr("onclick", "window.neonedLocate(true)"),
			),
		),
		Div(ID(NearbyDivID), PlaceholderDiv("Waiting for location...")),
	)
}
