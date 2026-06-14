<script>
import { fetchData } from "../api.js";

export default {
  name: "VehicleStats",
  emits: ["select-period"],
  props: {
    search: {
      type: String,
      default: "",
    },
    dateFrom: {
      type: String,
      default: "",
    },
    dateTo: {
      type: String,
      default: "",
    },
  },
  data() {
    return {
      stats: null,
      series: [],
      loading: true,
      error: null,
    };
  },
  computed: {
    // Geometry for the average-price-over-time line chart, or null when there
    // is nothing to plot. Coordinates are in the SVG's viewBox space.
    chart() {
      const data = this.series;
      if (!data.length) return null;

      const width = 640;
      const height = 240;
      const pad = { top: 16, right: 18, bottom: 38, left: 64 };
      const innerW = width - pad.left - pad.right;
      const innerH = height - pad.top - pad.bottom;

      const prices = data.map((d) => d.averagePrice);
      let min = Math.min(...prices);
      let max = Math.max(...prices);
      if (min === max) {
        // Flat line: pad the range so the point sits mid-height.
        const delta = min === 0 ? 1 : Math.abs(min) * 0.1;
        min -= delta;
        max += delta;
      }

      const n = data.length;
      const xAt = (i) => pad.left + (n === 1 ? innerW / 2 : (innerW * i) / (n - 1));
      const yAt = (v) => pad.top + innerH - ((v - min) / (max - min)) * innerH;

      const points = data.map((d, i) => ({
        ...d,
        cx: xAt(i),
        cy: yAt(d.averagePrice),
      }));
      const line = points.map((p) => `${p.cx},${p.cy}`).join(" ");
      const area = `${pad.left},${pad.top + innerH} ${line} ${pad.left + innerW},${pad.top + innerH}`;

      const yTicks = [max, (min + max) / 2, min].map((v) => ({ value: v, y: yAt(v) }));

      // Thin out x labels so they don't overlap on long ranges.
      const step = Math.ceil(n / 6);
      const xLabels = points.filter((_, i) => i % step === 0 || i === n - 1);

      return { width, height, pad, innerW, innerH, line, area, points, yTicks, xLabels };
    },
  },
  watch: {
    search() {
      this.load();
    },
    dateFrom() {
      this.load();
    },
    dateTo() {
      this.load();
    },
  },
  async mounted() {
    await this.load();
  },
  methods: {
    async load() {
      this.loading = true;
      this.error = null;
      try {
        const params = new URLSearchParams({
          search: this.search,
          dateFrom: this.dateFrom,
          dateTo: this.dateTo,
        });
        const [stats, series] = await Promise.all([
          fetchData(`/api/v1/vehicles/stats?${params}`),
          fetchData(`/api/v1/vehicles/price-series?${params}`),
        ]);
        this.stats = stats;
        this.series = series ?? [];
      } catch (err) {
        this.error = err.message;
      } finally {
        this.loading = false;
      }
    },
    formatNumber(value) {
      return value == null ? "—" : new Intl.NumberFormat().format(value);
    },
    formatPrice(value) {
      if (value == null) return "—";
      return new Intl.NumberFormat().format(Math.round(value));
    },
    yearRange(stats) {
      if (stats.minModelYear == null) return "—";
      if (stats.minModelYear === stats.maxModelYear) return String(stats.minModelYear);
      return `${stats.minModelYear}–${stats.maxModelYear}`;
    },
    monthLabel(period) {
      // "2024-03" -> "Mar '24".
      const [year, month] = period.split("-");
      const names = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
      return `${names[Number(month) - 1]} '${year.slice(2)}`;
    },
  },
};
</script>

<template>
  <div class="stats card">
    <div v-if="error" class="state error">Failed to load statistics: {{ error }}</div>
    <div v-else-if="!stats" class="state">Loading statistics…</div>
    <div v-else class="stats-grid" :class="{ stale: loading }">
      <div class="stat">
        <span class="stat-label">Cars</span>
        <span class="stat-value">{{ formatNumber(stats.vehicleCount) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Makes</span>
        <span class="stat-value">{{ formatNumber(stats.makeCount) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Orders</span>
        <span class="stat-value">{{ formatNumber(stats.orderCount) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Cheapest</span>
        <span class="stat-value">{{ formatPrice(stats.minPrice) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Most expensive</span>
        <span class="stat-value">{{ formatPrice(stats.maxPrice) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Average price</span>
        <span class="stat-value">{{ formatPrice(stats.averagePrice) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Avg mileage (km)</span>
        <span class="stat-value">{{ formatPrice(stats.averageMileage) }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">Model years</span>
        <span class="stat-value">{{ yearRange(stats) }}</span>
      </div>
    </div>

    <div v-if="!error" class="chart-section" :class="{ stale: loading }">
      <div class="chart-title">Average price of completed orders over time</div>
      <svg
        v-if="chart"
        class="chart"
        :viewBox="`0 0 ${chart.width} ${chart.height}`"
        preserveAspectRatio="xMidYMid meet"
        role="img"
        aria-label="Average price of completed orders per month"
      >
        <!-- Y grid lines and price labels. -->
        <g class="grid">
          <line
            v-for="tick in chart.yTicks"
            :key="`g${tick.y}`"
            :x1="chart.pad.left"
            :x2="chart.pad.left + chart.innerW"
            :y1="tick.y"
            :y2="tick.y"
          />
          <text
            v-for="tick in chart.yTicks"
            :key="`t${tick.y}`"
            class="axis-label"
            :x="chart.pad.left - 8"
            :y="tick.y + 4"
            text-anchor="end"
          >
            {{ formatPrice(tick.value) }}
          </text>
        </g>

        <!-- Filled area + trend line. -->
        <polygon class="area" :points="chart.area" />
        <polyline class="line" :points="chart.line" />

        <!-- Points: click to filter the listing to that month. -->
        <g class="points">
          <g
            v-for="p in chart.points"
            :key="p.period"
            class="point"
            @click="$emit('select-period', p.period)"
          >
            <circle class="hit" :cx="p.cx" :cy="p.cy" r="12" />
            <circle class="dot" :cx="p.cx" :cy="p.cy" r="3" />
            <title>{{ monthLabel(p.period) }}: {{ formatPrice(p.averagePrice) }} ({{ p.orderCount }} orders) — click to filter</title>
          </g>
        </g>

        <!-- X axis month labels. -->
        <text
          v-for="p in chart.xLabels"
          :key="`x${p.period}`"
          class="axis-label"
          :x="p.cx"
          :y="chart.height - 14"
          text-anchor="middle"
        >
          {{ monthLabel(p.period) }}
        </text>
      </svg>
      <div v-else class="state">No completed orders in this range.</div>
    </div>
  </div>
</template>

<style scoped>
.stats {
  margin-bottom: 1rem;
}
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 1rem;
  transition: opacity 0.15s ease;
}
.stats-grid.stale {
  opacity: 0.5;
}
.stat {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.stat-label {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  color: #6b7280;
}
.stat-value {
  font-size: 1.35rem;
  font-weight: 600;
}
.chart-section {
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid #eef0f3;
  transition: opacity 0.15s ease;
}
.chart-section.stale {
  opacity: 0.5;
}
.chart-title {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  color: #6b7280;
  margin-bottom: 0.5rem;
}
.chart {
  display: block;
  width: 100%;
  height: auto;
}
.chart .grid line {
  stroke: #eef0f3;
  stroke-width: 1;
}
.chart .axis-label {
  fill: #9ca3af;
  font-size: 11px;
}
.chart .area {
  fill: rgba(37, 99, 235, 0.1);
}
.chart .line {
  fill: none;
  stroke: #2563eb;
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}
.chart .point {
  cursor: pointer;
}
.chart .point .dot {
  fill: #2563eb;
  stroke: #fff;
  stroke-width: 1.5;
  transition: r 0.1s ease;
}
.chart .point .hit {
  fill: transparent;
}
.chart .point:hover .dot {
  r: 5;
}
</style>
