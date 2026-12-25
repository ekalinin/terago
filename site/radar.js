// Hero radar. Reads the same YAML files that TeraGo used to generate the demo pages.
(function () {
  var DATES = ["20231201", "20231202", "20231203"];
  var RINGS = ["Adopt", "Trial", "Assess", "Hold"];
  var RADII = [115, 180, 238, 288];
  // Same quadrant order as in the generated radar: clockwise from bottom right
  var QUADRANTS = ["Languages", "Frameworks", "Infrastructure", "Architecture"];
  var SHAPES = {
    same: "M-8,0a8,8 0 1,0 16,0a8,8 0 1,0 -16,0",
    in: "M0,-10L10,8L-10,8Z",
    out: "M0,10L10,-8L-10,-8Z",
    new: "M0,-12L3.2,-4L11.4,-3.7L5,1.5L7.1,9.7L0,5L-7.1,9.7L-5,1.5L-11.4,-3.7L-3.2,-4Z"
  };

  var svg = document.getElementById("chart");
  var datesBox = document.getElementById("dates");
  var changesList = document.getElementById("changes");
  var pageLink = document.getElementById("page-link");
  var blips = {};
  var timers = [];

  function add(parent, name, attrs, text) {
    var el = document.createElementNS("http://www.w3.org/2000/svg", name);
    Object.keys(attrs).forEach(function (key) { el.setAttribute(key, attrs[key]); });
    if (text) el.textContent = text;
    return parent.appendChild(el);
  }

  // Handles only the flat "key: value" structure of the sample files
  function parse(yaml) {
    var items = [];
    yaml.split("\n").forEach(function (line) {
      var match = line.match(/^\s+(- )?(\w+):\s*"(.*)"\s*$/);
      if (!match) return;
      if (match[1]) items.push({});
      items[items.length - 1][match[2]] = match[3];
    });
    return items;
  }

  function find(items, name) {
    return items.find(function (item) { return item.name === name; });
  }

  function drawGrid() {
    for (var i = RINGS.length - 1; i >= 0; i--) {
      add(svg, "circle", { r: RADII[i], class: "zone", style: "fill: var(--zone-" + (i + 1) + ")" });
    }
    add(svg, "path", { d: "M-288,0H288M0,-288V288", class: "axis" });
    RINGS.forEach(function (ring, i) {
      var inner = i ? RADII[i - 1] : 0;
      add(svg, "text", { x: 0, y: -(inner + RADII[i]) / 2 + 5, class: "ring-name" }, ring);
    });
    QUADRANTS.forEach(function (name, i) {
      var right = i === 0 || i === 3;
      add(svg, "text", {
        x: right ? 296 : -296,
        y: i < 2 ? 290 : -278,
        class: "quadrant-name",
        style: "text-anchor: " + (right ? "end" : "start")
      }, name);
    });
  }

  // Each technology keeps its angle, so a ring change is a move along the radius
  function createBlips(snapshots) {
    QUADRANTS.forEach(function (quadrant, q) {
      var names = [];
      snapshots.forEach(function (items) {
        items.forEach(function (item) {
          if (item.quadrant === quadrant && names.indexOf(item.name) < 0) names.push(item.name);
        });
      });
      names.forEach(function (name, i) {
        var group = add(svg, "g", { class: "blip gone" });
        add(group, "path", { d: SHAPES.same });
        // Labels on the left side go outwards, so neighbours do not overlap
        var left = q === 1 || q === 2;
        add(group, "text", left ? { x: -15, y: 6, style: "text-anchor: end" } : { y: 26 }, name);
        blips[name] = { el: group, angle: (q + (i + 1) / (names.length + 1)) * Math.PI / 2 };
      });
    });
  }

  function place(blip, ring) {
    var radius = ((ring ? RADII[ring - 1] : 0) + RADII[ring]) / 2;
    var x = Math.cos(blip.angle) * radius;
    var y = Math.sin(blip.angle) * radius;
    blip.el.style.transform = "translate(" + x + "px," + y + "px)";
    blip.el.style.setProperty("--halo", "var(--zone-" + (ring + 1) + ")");
  }

  function show(snapshots, index) {
    var current = snapshots[index];
    var previous = snapshots[index - 1];
    var changes = [];

    Object.keys(blips).forEach(function (name) {
      var blip = blips[name];
      var now = find(current, name);
      var before = previous && find(previous, name);
      var shape = "same";

      if (now) {
        var ring = RINGS.indexOf(now.ring);
        if (previous && !before) {
          shape = "new";
          changes.push([name, "new in " + now.ring]);
        } else if (before && before.ring !== now.ring) {
          shape = ring < RINGS.indexOf(before.ring) ? "in" : "out";
          changes.push([name, before.ring + " → " + now.ring]);
        }
        place(blip, ring);
      } else if (before) {
        changes.push([name, "deleted"]);
      }

      blip.el.setAttribute("class", "blip" + (now ? "" : " gone") + (shape === "same" ? "" : " changed"));
      blip.el.firstChild.setAttribute("d", SHAPES[shape]);
    });

    changesList.replaceChildren.apply(changesList, changes.map(function (change) {
      var item = document.createElement("li");
      var name = document.createElement("strong");
      name.textContent = change[0];
      item.append(name, " " + change[1]);
      return item;
    }));
    if (!previous) {
      var first = document.createElement("li");
      first.textContent = "The first radar, nothing to compare with yet.";
      first.style.gridColumn = "1 / -1";
      changesList.append(first);
    }

    Array.from(datesBox.children).forEach(function (button, i) {
      button.setAttribute("aria-pressed", String(i === index));
    });
    pageLink.href = "demo/" + DATES[index] + ".html";
  }

  function start(snapshots) {
    drawGrid();
    createBlips(snapshots);
    DATES.forEach(function (date, i) {
      var button = document.createElement("button");
      button.type = "button";
      button.textContent = date.replace(/(\d{4})(\d\d)(\d\d)/, "$1-$2-$3");
      button.addEventListener("click", function () {
        timers.forEach(clearTimeout);
        show(snapshots, i);
      });
      datesBox.append(button);
    });

    // Play the history once, then leave the control to the visitor
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) {
      show(snapshots, DATES.length - 1);
      return;
    }
    show(snapshots, 0);
    for (var i = 1; i < DATES.length; i++) {
      timers.push(setTimeout(show, i * 1800, snapshots, i));
    }
  }

  Promise.all(DATES.map(function (date) {
    return fetch("demo/" + date + ".yaml").then(function (response) {
      if (!response.ok) throw new Error(date + ": " + response.status);
      return response.text();
    });
  })).then(function (files) {
    start(files.map(parse));
  }).catch(function (error) {
    // The link to the generated page still works without the chart
    svg.style.display = datesBox.style.display = changesList.style.display = "none";
    console.error("Could not load the sample radar", error);
  });
})();
