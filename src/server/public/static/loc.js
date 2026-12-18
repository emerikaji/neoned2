(() => {
    const STORAGE_KEY = "neoned.lastCoords";
    const TARGET_SELECTOR = "#nearby-stops";

    function escapeHTML(value) {
        return String(value)
            .replaceAll("&", "&amp;")
            .replaceAll("<", "&lt;")
            .replaceAll(">", "&gt;")
            .replaceAll('"', "&quot;")
            .replaceAll("'", "&#39;");
    }

    function setNearbyMessage(message) {
        const el = document.querySelector(TARGET_SELECTOR);
        if (!el) return;
        el.innerHTML =
            '<p class="rounded-xl border border-slate-200 bg-white p-4 text-sm text-slate-500">' +
            escapeHTML(message) +
            "</p>";
    }

    function readCachedCoords() {
        try {
            const raw = sessionStorage.getItem(STORAGE_KEY);
            if (!raw) return null;
            const parsed = JSON.parse(raw);
            if (
                parsed &&
                typeof parsed.lat === "number" &&
                typeof parsed.lon === "number" &&
                Number.isFinite(parsed.lat) &&
                Number.isFinite(parsed.lon)
            ) {
                return parsed;
            }
        } catch (_) {
            // Ignore storage access errors (e.g. private browsing restrictions).
        }
        return null;
    }

    function writeCachedCoords(coords) {
        try {
            sessionStorage.setItem(STORAGE_KEY, JSON.stringify(coords));
        } catch (_) {
            // Ignore storage access errors.
        }
    }

    function fetchNearby(lat, lon) {
        const url =
            "/stops/nearby?lat=" +
            encodeURIComponent(lat) +
            "&lon=" +
            encodeURIComponent(lon);

        if (window.htmx) {
            window.htmx.ajax("GET", url, {
                target: TARGET_SELECTOR,
                swap: "innerHTML",
            });
        }
    }

    window.neonedLocate = function locate(forceFresh = false) {
        if (!forceFresh) {
            const cached = readCachedCoords();
            if (cached) {
                fetchNearby(cached.lat, cached.lon);
                return;
            }
        }

        if (!navigator.geolocation) {
            setNearbyMessage(
                "Geolocation is not supported by this browser. Use stop search above."
            );
            return;
        }

        setNearbyMessage("Requesting your location...");
        navigator.geolocation.getCurrentPosition(
            (pos) => {
                const coords = {
                    lat: pos.coords.latitude,
                    lon: pos.coords.longitude,
                };
                writeCachedCoords(coords);
                fetchNearby(coords.lat, coords.lon);
            },
            (err) => {
                setNearbyMessage(
                    `Location unavailable (${err.message}). Use stop search above.`
                );
            },
            {
                enableHighAccuracy: true,
                timeout: 10000,
                maximumAge: forceFresh ? 0 : 60000,
            }
        );
    };

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", () => window.neonedLocate(false), {
            once: true,
        });
    } else {
        window.neonedLocate(false);
    }

    document.body.addEventListener("htmx:configRequest", (event) => {
        if (event.detail.path !== "/stops/search") return;
        try {
            const coords = JSON.parse(sessionStorage.getItem("neoned.lastCoords") || "null");
            if (coords && Number.isFinite(coords.lat) && Number.isFinite(coords.lon)) {
                event.detail.parameters.lat = coords.lat;
                event.detail.parameters.lon = coords.lon;
            }
        } catch (_) {
            // these parameters are optional.
        }
    });
})();