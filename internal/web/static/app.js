/*
 * ponnoKhoj map glue. This is the only hand-written JavaScript in the
 * project (see docs/adr/0008-map-glue-script.md): Leaflet cannot be started
 * from HTML alone. Everything works without it; lat/lng fields and the
 * district selector are plain form controls.
 *
 * Leaflet (42 KB gzipped) is fetched only when a map is about to be seen:
 * pages without a map, and the home page until "Exact location" is chosen,
 * never download it.
 */
(function () {
  "use strict";

  function textNode(label) {
    var span = document.createElement("span");
    span.textContent = label; // never innerHTML: labels are vendor-supplied
    return span;
  }

  // ---- loading Leaflet on demand -------------------------------------------
  var leafletWaiters = null;
  function withLeaflet(cb) {
    if (window.L) { cb(); return; }
    if (leafletWaiters) { leafletWaiters.push(cb); return; }
    leafletWaiters = [cb];
    var body = document.body;
    var css = document.createElement("link");
    css.rel = "stylesheet";
    css.href = body.dataset.leafletCss;
    document.head.insertBefore(css, document.head.querySelector('link[rel="stylesheet"]'));
    var js = document.createElement("script");
    js.src = body.dataset.leafletJs;
    js.onload = function () {
      var waiting = leafletWaiters;
      leafletWaiters = null;
      waiting.forEach(function (fn) { fn(); });
    };
    document.head.appendChild(js);
  }

  // A pin that carries its price, built from text nodes only.
  function priceIcon(m) {
    var wrap = document.createElement("div");
    wrap.appendChild(textNode(m.price));
    return L.divIcon({ className: "pk-pin" + (m.best ? " best" : ""), html: wrap.firstChild, iconSize: [0, 0] });
  }

  // Price tags must stay readable without losing their place: a tag that
  // collides is lifted once on its own leader; past that it folds into the
  // cheaper tag it covers, which then reads "৳410 +2". Zooming in re-runs
  // this, so folded prices come back as the pins separate.
  var bnDigits = "০১২৩৪৫৬৭৮৯";
  function localDigits(n) {
    var s = String(n);
    if (document.documentElement.lang !== "bn") { return s; }
    return s.replace(/[0-9]/g, function (d) { return bnDigits.charAt(+d); });
  }
  function declutter(map, tags) {
    var placed = [];
    var overlaps = function (a, b) { return a.l < b.r + 2 && a.r > b.l - 2 && a.t < b.b + 2 && a.b > b.t - 2; };
    tags.slice().sort(function (a, b) { return a.v - b.v; }).forEach(function (t) {
      var icon = t.marker.getElement();
      var tag = icon && icon.firstChild;
      if (!tag) { return; }
      if (tag.dataset.price === undefined) { tag.dataset.price = tag.textContent; }
      tag.textContent = tag.dataset.price;
      tag.classList.remove("folded", "lifted");
      icon.setAttribute("tabindex", "0");
      var p = map.latLngToContainerPoint(t.marker.getLatLng());
      var w = tag.offsetWidth, h = tag.offsetHeight;
      var boxAt = function (lift) { return { l: p.x - w / 2, r: p.x + w / 2, t: p.y - lift - h, b: p.y - lift }; };
      var lifts = [8, 8 + h + 4];
      for (var i = 0; i < lifts.length; i++) {
        var box = boxAt(lifts[i]);
        if (!placed.some(function (q) { return overlaps(box, q.box); })) {
          placed.push({ box: box, tag: tag, folded: 0 });
          tag.style.transform = "translate(-50%, " + (-lifts[i]) + "px)";
          tag.style.setProperty("--lift", lifts[i]);
          tag.classList.toggle("lifted", i > 0);
          return;
        }
      }
      var base = boxAt(8);
      var host = placed.filter(function (q) { return overlaps(base, q.box); })[0] || placed[placed.length - 1];
      host.folded++;
      host.tag.textContent = host.tag.dataset.price + " +" + localDigits(host.folded);
      tag.classList.add("folded");
      icon.setAttribute("tabindex", "-1"); // folded into another tag: out of the tab order too
    });
  }

  function initMap(el) {
    if (el._pkMap || !window.L) { return; }
    var body = document.body;
    var lat = parseFloat(el.dataset.lat);
    var lng = parseFloat(el.dataset.lng);
    if (isNaN(lat) || isNaN(lng)) { return; }
    var map = L.map(el, { scrollWheelZoom: false }).setView([lat, lng], parseInt(el.dataset.zoom || "13", 10));
    el._pkMap = map;
    // The map's box can still change after it starts (fonts settling, the
    // sticky rail, a phone turning): keep Leaflet's idea of its size true.
    if ("ResizeObserver" in window) {
      new ResizeObserver(function () { map.invalidateSize(); }).observe(el);
    }
    L.tileLayer(body.dataset.mapTiles, { maxZoom: 19, attribution: body.dataset.tileAttribution }).addTo(map);
    // Wheel zoom only once the map has been clicked into, so the page
    // scrolls past it.
    map.on("focus click", function () { map.scrollWheelZoom.enable(); });
    map.on("blur mouseout", function () { map.scrollWheelZoom.disable(); });

    var markers = [];
    try { markers = JSON.parse(el.dataset.markers || "[]"); } catch (e) { markers = []; }
    var points = [];
    var tags = [];
    // Cheapest on top: rank the price pins so a dearer tag never covers a
    // cheaper one.
    var byPrice = markers.filter(function (m) { return m.price; }).sort(function (a, b) { return (a.v || 0) - (b.v || 0); });
    markers.forEach(function (m) {
      var opts = {};
      if (m.price) {
        opts = { icon: priceIcon(m), title: m.label, riseOnHover: true, zIndexOffset: (byPrice.length - byPrice.indexOf(m)) * 100 };
      }
      var marker = L.marker([m.lat, m.lng], opts).addTo(map);
      if (m.label) { marker.bindPopup(textNode(m.label)); }
      if (m.price) { tags.push({ marker: marker, v: m.v || 0 }); }
      points.push([m.lat, m.lng]);
    });
    if (tags.length > 1) {
      map.on("zoomend viewreset", function () { declutter(map, tags); });
      setTimeout(function () { declutter(map, tags); }, 0);
    }
    if (el.dataset.radius) {
      var circle = L.circle([lat, lng], { radius: parseFloat(el.dataset.radius), weight: 1, fillOpacity: 0.05 }).addTo(map);
      map.fitBounds(circle.getBounds());
    } else if (points.length > 1) {
      map.fitBounds(points, { padding: [40, 40], maxZoom: 15 });
    } else if (points.length === 1) {
      // One shop: centre on it. The page's centre is only the area's
      // centroid, which can leave a lone pin off screen.
      map.setView(points[0], Math.max(map.getZoom(), 14));
    }

    var latInput = el.dataset.latInput && document.getElementById(el.dataset.latInput);
    var lngInput = el.dataset.lngInput && document.getElementById(el.dataset.lngInput);
    if (!latInput || !lngInput) { return; }
    var pin = null;
    function write(la, ln) {
      latInput.value = la.toFixed(6);
      lngInput.value = ln.toFixed(6);
      var whereInput = el.dataset.whereInput && document.getElementById(el.dataset.whereInput);
      if (whereInput && !whereInput.checked) {
        whereInput.checked = true;
        whereInput.dispatchEvent(new Event("change", { bubbles: true }));
      }
    }
    function place(la, ln) {
      pin = L.marker([la, ln], { draggable: true }).addTo(map);
      pin.on("dragend", function () { var p = pin.getLatLng(); write(p.lat, p.lng); });
    }
    el._pkSetPin = function (la, ln, pan) {
      if (!pin) { place(la, ln); } else { pin.setLatLng([la, ln]); }
      write(la, ln);
      if (pan) { map.setView([la, ln], Math.max(map.getZoom(), 14)); }
    };
    if (latInput.value && lngInput.value) {
      var la = parseFloat(latInput.value), ln = parseFloat(lngInput.value);
      if (!isNaN(la) && !isNaN(ln)) {
        place(la, ln);
        map.setView([la, ln], Math.max(map.getZoom(), 14));
      }
    }
    map.on("click", function (e) { el._pkSetPin(e.latlng.lat, e.latlng.lng, false); });
  }

  // Maps start when they come near the screen (and are not inside a hidden
  // panel, which never intersects).
  var observer = ("IntersectionObserver" in window) ? new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      if (!entry.isIntersecting) { return; }
      observer.unobserve(entry.target);
      withLeaflet(function () { initMap(entry.target); });
    });
  }, { rootMargin: "300px 0px" }) : null;

  function watchMaps(root) {
    var maps = [];
    if (root.matches && root.matches("[data-map]")) { maps.push(root); }
    root.querySelectorAll("[data-map]").forEach(function (m) { maps.push(m); });
    maps.forEach(function (m) {
      if (m._pkWatched) { return; }
      m._pkWatched = true;
      if (observer) { observer.observe(m); } else { withLeaflet(function () { initMap(m); }); }
    });
  }

  // "By area" / "Exact location": show the chosen panel only. Without
  // JavaScript both panels stay visible and the radio decides.
  function initWhere(root) {
    var group = root.querySelector("[data-where-group]");
    if (!group) { return; }
    var panels = group.querySelectorAll("[data-where]");
    function sync() {
      var checked = group.querySelector('input[name="where"]:checked');
      var where = checked ? checked.value : "area";
      panels.forEach(function (p) {
        var show = p.dataset.where === where;
        p.classList.toggle("is-hidden", !show);
        if (show) {
          p.querySelectorAll("[data-map]").forEach(function (m) {
            if (m._pkMap) { setTimeout(function () { m._pkMap.invalidateSize(); }, 0); }
          });
        }
      });
    }
    group.querySelectorAll('input[name="where"]').forEach(function (r) { r.addEventListener("change", sync); });
    sync();
  }

  // Position markers that CSP-safe markup cannot style inline. The estimate's
  // "most likely" dot starts at the low end and settles into place (the
  // transition lives in the stylesheet).
  function initPositions(root) {
    var dots = root.querySelectorAll("[data-pos]");
    if (!dots.length) { return; }
    requestAnimationFrame(function () {
      requestAnimationFrame(function () {
        dots.forEach(function (el) {
          var v = parseFloat(el.dataset.pos);
          if (!isNaN(v)) { el.style.left = Math.max(0, Math.min(100, v)) + "%"; }
        });
      });
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    watchMaps(document);
    initWhere(document);
    initPositions(document);
    document.body.addEventListener("htmx:afterSwap", function (e) {
      initPositions(e.target);
      watchMaps(e.target);
    });

    document.querySelectorAll("[data-geolocate]").forEach(function (btn) {
      if (!navigator.geolocation) { return; }
      btn.hidden = false;
      btn.addEventListener("click", function () {
        navigator.geolocation.getCurrentPosition(function (pos) {
          var el = document.getElementById(btn.dataset.geolocate);
          if (!el) { return; }
          withLeaflet(function () {
            initMap(el);
            if (el._pkSetPin) { el._pkSetPin(pos.coords.latitude, pos.coords.longitude, true); }
          });
        }, function () {
          btn.textContent = btn.dataset.failedText;
        }, { enableHighAccuracy: false, timeout: 10000, maximumAge: 600000 });
      });
    });
  });
})();
