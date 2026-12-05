// The views of a page of photos: the #view-table and #view-map links switch
// between #table-view and #map-view, and #photo-map takes its photos from the
// url in its data-spots. A page with a #view-rows link also shows #photo-grid
// as rows of photos in their own shapes. #map and #rows in the url are those.
(function() {
    var tableView = document.getElementById('table-view');
    var searchForm = document.getElementById('photo-search');
    var mapView = document.getElementById('map-view');
    var tableBtn = document.getElementById('view-table');
    var mapBtn = document.getElementById('view-map');
    var rowsBtn = document.getElementById('view-rows');
    var grid = document.getElementById('photo-grid');
    var map = null;

    // Lines of photos in their own shapes, each filling the width. A line's
    // height follows from what is on it; the breaks are those that keep the
    // heights nearest to that of three 3:2 landscapes, with no line of fewer
    // than three photos (two where the page is narrow).
    var justified = 0; // the width last laid out
    function justify() {
        var tiles = Array.prototype.slice.call(grid.children);
        if (!grid.classList.contains('rows')) {
            tiles.forEach(function(t) { t.style.width = t.style.height = ''; });
            return;
        }
        var width = grid.getBoundingClientRect().width;
        if (!width || width === justified) { return; }
        justified = width;

        var gap = parseFloat(getComputedStyle(grid).columnGap) || 0;
        var least = width < 600 ? 2 : 3;
        var target = width / (least * 1.5);
        var ratios = tiles.map(function(t) {
            var img = t.querySelector('img');
            return img.getAttribute('width') / img.getAttribute('height') || 1;
        });
        function height(from, to) {
            var sum = ratios.slice(from, to).reduce(function(a, b) { return a + b; }, 0);
            return (width - gap * (to - from - 1)) / sum;
        }

        // best[i] is the cheapest way to lay out the first i photos
        var n = tiles.length, best = [{cost: 0}];
        for (var to = least; to <= n; to++) {
            for (var from = to - least; from >= 0; from--) {
                if (!best[from]) { continue; }
                var h = height(from, to);
                var cost = best[from].cost + Math.pow(Math.log(h / target), 2);
                if (!best[to] || cost < best[to].cost) { best[to] = {cost: cost, from: from}; }
                if (h < target / 2) { break; }
            }
        }
        var lines = [];
        for (var end = n; end > 0 && best[end]; end = best[end].from) { lines.push([best[end].from, end]); }
        // too few photos for even one line: they aren't blown up to fill it
        if (!lines.length) { lines.push([0, n]); }

        lines.forEach(function(line) {
            var h = height(line[0], line[1]);
            if (line[1] - line[0] < least) { h = Math.min(h, target); }
            for (var i = line[0]; i < line[1]; i++) {
                // a hair under, so that rounding never wraps the last of a line
                tiles[i].style.width = (Math.floor(ratios[i] * h * 100) / 100 - 0.01) + 'px';
                tiles[i].style.height = h + 'px';
            }
        });
    }
    if (grid && window.ResizeObserver) { new ResizeObserver(justify).observe(grid); }

    function show(which) {
        var isMap = which === 'map';
        tableView.hidden = isMap;
        if (searchForm) { searchForm.hidden = isMap; }
        mapView.hidden = !isMap;
        if (grid) {
            grid.classList.toggle('rows', which === 'rows');
            justified = 0;
            justify();
        }
        tableBtn.setAttribute('aria-pressed', String(which === 'table'));
        mapBtn.setAttribute('aria-pressed', String(isMap));
        if (rowsBtn) { rowsBtn.setAttribute('aria-pressed', String(which === 'rows')); }
        if (isMap) { loadMap(); }
        try { history.replaceState(null, '', which === 'table' ? location.pathname + location.search : '#' + which); } catch (e) {}
    }
    tableBtn.addEventListener('click', function(e) { e.preventDefault(); show('table'); });
    mapBtn.addEventListener('click', function(e) { e.preventDefault(); show('map'); });
    if (rowsBtn) { rowsBtn.addEventListener('click', function(e) { e.preventDefault(); show('rows'); }); }

    function loadScript(src) {
        return new Promise(function(resolve, reject) {
            var s = document.createElement('script');
            s.src = src; s.onload = resolve; s.onerror = reject;
            document.head.appendChild(s);
        });
    }

    function loadStyle(href) {
        var l = document.createElement('link');
        l.rel = 'stylesheet'; l.href = href;
        document.head.appendChild(l);
    }

    function esc(s) {
        var d = document.createElement('div');
        d.textContent = s || '';
        return d.innerHTML;
    }

    // the map is made the first time it is looked at, when it has a size
    function loadMap() {
        if (map) { map.invalidateSize(); return; }
        var el = document.getElementById('photo-map');
        map = true; // claimed: a second click while loading does nothing
        loadStyle('https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.min.css');
        loadStyle('https://cdnjs.cloudflare.com/ajax/libs/leaflet.markercluster/1.5.3/MarkerCluster.css');
        loadStyle('https://cdnjs.cloudflare.com/ajax/libs/leaflet.markercluster/1.5.3/MarkerCluster.Default.css');
        loadScript('https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.min.js')
            .then(function() { return loadScript('https://cdnjs.cloudflare.com/ajax/libs/leaflet.markercluster/1.5.3/leaflet.markercluster.js'); })
            .then(function() { return fetch(el.dataset.spots); })
            .then(function(r) { return r.json(); })
            .then(function(spots) { buildMap(el, spots); })
            .catch(function(err) { map = null; el.textContent = 'Could not load the map: ' + err.message; });
    }

    function buildMap(el, spots) {
        L.Icon.Default.imagePath = 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/';
        map = L.map(el).setView([20, 0], 2);
        new ResizeObserver(function() { map.invalidateSize(); }).observe(el);
        document.addEventListener('keydown', function(e) { if (e.key === 'Escape') { map.closePopup(); } });
        L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
            maxZoom: 19,
            attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        }).addTo(map);

        var SIZE = 120, COLS = 3, FEW = 6, GAP = 4;
        var POPUP = {minWidth: 0, maxWidth: COLS * (SIZE + GAP)};
        function thumb(s) {
            return '<a class="map-photo" data-photo="' + esc(s.id) + '" href="/gallery/' + esc(s.id) + '" title="' +
                esc([s.title, s.date].filter(Boolean).join(' · ')) + '">' +
                '<img class="map-thumb" width="' + SIZE + '" height="' + SIZE + '" src="' + esc(s.thumb) + '" alt=""></a>';
        }
        function popupFor(group) {
            var cols = Math.min(group.length, COLS);
            return '<div class="map-popup" style="width:' + (cols * (SIZE + GAP)) + 'px">' + group.map(thumb).join('') + '</div>';
        }

        var cluster = L.markerClusterGroup({zoomToBoundsOnClick: false});
        cluster.on('clusterclick', function(e) {
            var markers = e.layer.getAllChildMarkers();
            if (markers.length <= FEW) {
                L.popup(POPUP).setLatLng(e.layer.getLatLng())
                    .setContent(popupFor(markers.map(function(m) { return m.spot; }))).openOn(map);
                return;
            }
            var b = e.layer.getBounds();
            if (b.getSouthWest().equals(b.getNorthEast())) { e.layer.spiderfy(); }
            else { e.layer.zoomToBounds({padding: [30, 30]}); }
        });
        spots.forEach(function(s) {
            var m = L.marker([s.lat, s.lng]).bindPopup(popupFor([s]), POPUP);
            m.spot = s;
            cluster.addLayer(m);
        });
        map.addLayer(cluster);
        map.invalidateSize();
        if (spots.length > 0) { map.fitBounds(cluster.getBounds().pad(0.1), {maxZoom: 14}); }
    }

    if (location.hash === '#map') { show('map'); }
    if (location.hash === '#rows' && rowsBtn) { show('rows'); }
})();
