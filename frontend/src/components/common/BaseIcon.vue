<script>
import { h } from "vue";

const iconMap = {
  logo: [
    ["path", { d: "M12 2 3.5 6.8v10.4L12 22l8.5-4.8V6.8L12 2Z" }],
    ["path", { d: "m8.5 15.5 1.1-7h4.8l1.1 7" }],
    ["path", { d: "M9.4 12.4h5.2" }],
  ],
  dashboard: [
    ["rect", { x: "3", y: "3", width: "7", height: "7", rx: "2" }],
    ["rect", { x: "14", y: "3", width: "7", height: "7", rx: "2" }],
    ["rect", { x: "3", y: "14", width: "7", height: "7", rx: "2" }],
    ["rect", { x: "14", y: "14", width: "7", height: "7", rx: "2" }],
  ],
  folder: [
    ["path", { d: "M3 6.5A2.5 2.5 0 0 1 5.5 4H10l2 2h6.5A2.5 2.5 0 0 1 21 8.5v8A2.5 2.5 0 0 1 18.5 19h-13A2.5 2.5 0 0 1 3 16.5v-10Z" }],
  ],
  layers: [
    ["path", { d: "m12 2 9 5-9 5-9-5 9-5Z" }],
    ["path", { d: "m3 12 9 5 9-5" }],
    ["path", { d: "m3 17 9 5 9-5" }],
  ],
  daily: [
    ["rect", { x: "4", y: "3", width: "16", height: "18", rx: "2" }],
    ["path", { d: "M8 7h8M8 11h8M8 15h5" }],
  ],
  weekly: [
    ["rect", { x: "3", y: "5", width: "18", height: "16", rx: "2" }],
    ["path", { d: "M16 3v4M8 3v4M3 10h18M8 14h.01M12 14h.01M16 14h.01M8 18h.01M12 18h.01" }],
  ],
  history: [
    ["path", { d: "M3 12a9 9 0 1 0 3-6.7L3 8" }],
    ["path", { d: "M3 3v5h5M12 7v5l3 2" }],
  ],
  bot: [
    ["rect", { x: "4", y: "7", width: "16", height: "13", rx: "3" }],
    ["path", { d: "M12 3v4M8 12h.01M16 12h.01M8 16h8" }],
  ],
  settings: [
    ["circle", { cx: "12", cy: "12", r: "3.5" }],
    ["path", { d: "M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-2.83 2.83-.06-.06a1.7 1.7 0 0 0-1.88-.34A1.7 1.7 0 0 0 14 20.92V21h-4v-.08A1.7 1.7 0 0 0 8.97 19.4a1.7 1.7 0 0 0-1.88.34l-.06.06-2.83-2.83.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.52-1.03H3v-4h.08A1.7 1.7 0 0 0 4.6 8.97a1.7 1.7 0 0 0-.34-1.88L4.2 7.03 7.03 4.2l.06.06A1.7 1.7 0 0 0 8.97 4.6 1.7 1.7 0 0 0 10 3.08V3h4v.08a1.7 1.7 0 0 0 1.03 1.52 1.7 1.7 0 0 0 1.88-.34l.06-.06 2.83 2.83-.06.06a1.7 1.7 0 0 0-.34 1.88A1.7 1.7 0 0 0 20.92 10H21v4h-.08A1.7 1.7 0 0 0 19.4 15Z" }],
  ],
  search: [
    ["circle", { cx: "11", cy: "11", r: "7" }],
    ["path", { d: "m20 20-3.6-3.6" }],
  ],
  building: [
    ["path", { d: "M4 21V5l8-3 8 3v16M9 9h.01M15 9h.01M9 13h.01M15 13h.01M9 17h.01M15 17h.01M2 21h20" }],
  ],
  chevronDown: [
    ["path", { d: "m7 10 5 5 5-5" }],
  ],
  refresh: [
    ["path", { d: "M20 6v5h-5M4 18v-5h5" }],
    ["path", { d: "M18.5 9A7 7 0 0 0 6 6.5L4 11M5.5 15A7 7 0 0 0 18 17.5l2-4.5" }],
  ],
  sparkles: [
    ["path", { d: "m12 3 1.1 3.4L16.5 7.5l-3.4 1.1L12 12l-1.1-3.4-3.4-1.1 3.4-1.1L12 3ZM18 13l.8 2.2L21 16l-2.2.8L18 19l-.8-2.2L15 16l2.2-.8L18 13ZM6 14l.7 1.8L8.5 16.5l-1.8.7L6 19l-.7-1.8-1.8-.7 1.8-.7L6 14Z" }],
  ],
  pulse: [
    ["path", { d: "M3 12h4l2-6 4 12 2-6h6" }],
  ],
  clock: [
    ["circle", { cx: "12", cy: "12", r: "9" }],
    ["path", { d: "M12 7v5l3 2" }],
  ],
  branch: [
    ["circle", { cx: "6", cy: "5", r: "2" }],
    ["circle", { cx: "18", cy: "7", r: "2" }],
    ["circle", { cx: "6", cy: "19", r: "2" }],
    ["path", { d: "M6 7v10M8 7h8M8 17c5 0 8-2 8-8" }],
  ],
  scan: [
    ["path", { d: "M4 7V4h3M17 4h3v3M20 17v3h-3M7 20H4v-3" }],
    ["circle", { cx: "12", cy: "12", r: "3" }],
  ],
  file: [
    ["path", { d: "M6 2h8l4 4v16H6V2Z" }],
    ["path", { d: "M14 2v5h5" }],
  ],
  git: [
    ["circle", { cx: "6", cy: "5", r: "2" }],
    ["circle", { cx: "18", cy: "19", r: "2" }],
    ["circle", { cx: "6", cy: "19", r: "2" }],
    ["path", { d: "M6 7v10M8 5h3a3 3 0 0 1 3 3v8a3 3 0 0 0 3 3" }],
  ],
  arrowRight: [
    ["path", { d: "M5 12h14M13 6l6 6-6 6" }],
  ],
  check: [
    ["path", { d: "m5 12 4 4L19 6" }],
  ],
  plus: [
    ["path", { d: "M12 5v14M5 12h14" }],
  ],
  x: [
    ["path", { d: "M18 6 6 18M6 6l12 12" }],
  ],
  trash: [
    ["path", { d: "M3 6h18M8 6V3h8v3M19 6l-1 15H6L5 6M10 10v7M14 10v7" }],
  ],
  more: [
    ["circle", { cx: "5", cy: "12", r: "1" }],
    ["circle", { cx: "12", cy: "12", r: "1" }],
    ["circle", { cx: "19", cy: "12", r: "1" }],
  ],
  inbox: [
    ["path", { d: "M4 4h16v13H4V4Z" }],
    ["path", { d: "M4 14h4l2 3h4l2-3h4" }],
  ],
};

export default {
  name: "BaseIcon",
  props: {
    name: {
      type: String,
      required: true,
    },
    size: {
      type: Number,
      default: 18,
    },
    strokeWidth: {
      type: Number,
      default: 1.8,
    },
  },
  setup(props) {
    return () => {
      const nodes = iconMap[props.name] || iconMap.file;

      return h(
        "svg",
        {
          width: props.size,
          height: props.size,
          viewBox: "0 0 24 24",
          fill: "none",
          stroke: "currentColor",
          "stroke-width": props.strokeWidth,
          "stroke-linecap": "round",
          "stroke-linejoin": "round",
          "aria-hidden": "true",
        },
        nodes.map(([tag, attributes]) => h(tag, attributes)),
      );
    };
  },
};
</script>
