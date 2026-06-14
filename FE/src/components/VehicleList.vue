<script>
import { fetchData } from "../api.js";
import VehicleStats from "./VehicleStats.vue";
import DatePicker from "./DatePicker.vue";

const COLUMNS = [
  { key: "make", label: "Make" },
  { key: "model", label: "Model" },
  { key: "version", label: "Version" },
  { key: "color", label: "Color" },
  { key: "modelYear", label: "Year" },
];

export default {
  name: "VehicleList",
  components: { VehicleStats, DatePicker },
  emits: ["select"],
  data() {
    return {
      columns: COLUMNS,
      vehicles: [],
      total: 0,
      loading: true,
      error: null,
      // Query state.
      search: "",
      appliedSearch: "", // debounced search shared with the stats panel
      dateFrom: "",
      dateTo: "",
      appliedDateFrom: "", // last valid date, shared with the list/stats query
      appliedDateTo: "",
      sort: "make",
      order: "asc",
      page: 1,
      pageSize: 20,
      searchTimer: null,
    };
  },
  computed: {
    totalPages() {
      return Math.max(1, Math.ceil(this.total / this.pageSize));
    },
    rangeStart() {
      return this.total === 0 ? 0 : (this.page - 1) * this.pageSize + 1;
    },
    rangeEnd() {
      return Math.min(this.page * this.pageSize, this.total);
    },
  },
  watch: {
    // React after v-model has assigned the new value, so onDateInput always
    // sees the up-to-date field values.
    dateFrom() {
      this.onDateInput();
    },
    dateTo() {
      this.onDateInput();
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
          dateFrom: this.appliedDateFrom,
          dateTo: this.appliedDateTo,
          sort: this.sort,
          order: this.order,
          page: String(this.page),
          pageSize: String(this.pageSize),
        });
        const data = await fetchData(`/api/v1/vehicles?${params}`);
        this.vehicles = data.items ?? [];
        this.total = data.total ?? 0;
      } catch (err) {
        this.error = err.message;
      } finally {
        this.loading = false;
      }
    },
    onSearchInput() {
      // Debounce so we don't fire a request on every keystroke.
      clearTimeout(this.searchTimer);
      this.searchTimer = setTimeout(() => {
        this.page = 1;
        this.appliedSearch = this.search;
        this.load();
      }, 300);
    },
    isValidDateInput(value) {
      // Empty (no bound) or a real YYYY-MM-DD date. Compare components locally
      // (no toISOString round-trip, which is UTC and rejects valid dates in
      // timezones east of UTC).
      if (value === "") return true;
      if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
      const [y, m, d] = value.split("-").map(Number);
      const date = new Date(y, m - 1, d);
      return date.getFullYear() === y && date.getMonth() === m - 1 && date.getDate() === d;
    },
    onDateInput() {
      // Only re-query once both fields hold a usable value, so we don't fire on
      // every partial keystroke.
      if (!this.isValidDateInput(this.dateFrom) || !this.isValidDateInput(this.dateTo)) {
        return;
      }
      if (this.dateFrom === this.appliedDateFrom && this.dateTo === this.appliedDateTo) {
        return;
      }
      this.appliedDateFrom = this.dateFrom;
      this.appliedDateTo = this.dateTo;
      this.page = 1;
      this.load();
    },
    onSelectPeriod(period) {
      // Clicking a chart point narrows the filter to that month. Setting the
      // date fields drives the DatePickers and the watchers re-run the query.
      const [year, month] = period.split("-").map(Number);
      const lastDay = new Date(year, month, 0).getDate();
      this.dateFrom = `${period}-01`;
      this.dateTo = `${period}-${String(lastDay).padStart(2, "0")}`;
    },
    sortBy(key) {
      if (this.sort === key) {
        this.order = this.order === "asc" ? "desc" : "asc";
      } else {
        this.sort = key;
        this.order = "asc";
      }
      this.page = 1;
      this.load();
    },
    sortIndicator(key) {
      if (this.sort !== key) return "";
      return this.order === "asc" ? " ▲" : " ▼";
    },
    goToPage(page) {
      const next = Math.min(Math.max(1, page), this.totalPages);
      if (next !== this.page) {
        this.page = next;
        this.load();
      }
    },
  },
};
</script>

<template>
  <div>
    <p class="subtitle">
      Vehicles available in the catalog<span v-if="!error"> ({{ total }})</span>
    </p>

    <div class="toolbar">
      <input
        v-model="search"
        @input="onSearchInput"
        type="search"
        class="search"
        placeholder="Search make, model, version, color, year…"
      />
      <div class="date-range">
        <label>
          Orders from
          <DatePicker
            v-model="dateFrom"
            :invalid="!isValidDateInput(dateFrom)"
          />
        </label>
        <label>
          to
          <DatePicker
            v-model="dateTo"
            :invalid="!isValidDateInput(dateTo)"
          />
        </label>
      </div>
    </div>

    <VehicleStats
      :search="appliedSearch"
      :date-from="appliedDateFrom"
      :date-to="appliedDateTo"
      @select-period="onSelectPeriod"
    />

    <div class="card">
      <div v-if="error" class="state error">Failed to load vehicles: {{ error }}</div>
      <template v-else>
        <table>
          <thead>
            <tr>
              <th
                v-for="column in columns"
                :key="column.key"
                class="sortable"
                @click="sortBy(column.key)"
              >
                {{ column.label }}{{ sortIndicator(column.key) }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="vehicle in vehicles"
              :key="vehicle.vehicleId"
              class="clickable"
              @click="$emit('select', vehicle)"
            >
              <td>{{ vehicle.make }}</td>
              <td>{{ vehicle.model }}</td>
              <td>{{ vehicle.version || "—" }}</td>
              <td>{{ vehicle.color || "—" }}</td>
              <td>{{ vehicle.modelYear }}</td>
            </tr>
          </tbody>
        </table>

        <div v-if="loading" class="state">Loading vehicles…</div>
        <div v-else-if="vehicles.length === 0" class="state">No vehicles found.</div>

        <div class="pagination">
          <span class="range">
            <template v-if="total > 0">{{ rangeStart }}–{{ rangeEnd }} of {{ total }}</template>
            <template v-else>No results</template>
          </span>
          <span class="pager">
            <button :disabled="page <= 1" @click="goToPage(page - 1)">‹ Prev</button>
            <span class="page-info">Page {{ page }} of {{ totalPages }}</span>
            <button :disabled="page >= totalPages" @click="goToPage(page + 1)">Next ›</button>
          </span>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  margin-bottom: 1rem;
}
.search {
  width: 100%;
  box-sizing: border-box;
  padding: 0.6rem 0.75rem;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 0.95rem;
}
.search:focus {
  outline: none;
  border-color: #2563eb;
}
.date-range {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  margin-top: 0.6rem;
}
.date-range label {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.85rem;
  color: #6b7280;
}
th.sortable {
  cursor: pointer;
  user-select: none;
  white-space: nowrap;
}
th.sortable:hover {
  color: #1a1a2e;
}
.pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.75rem;
  padding-top: 1rem;
  color: #6b7280;
  font-size: 0.9rem;
}
.pager {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.pager button {
  border: 1px solid #d1d5db;
  background: #fff;
  border-radius: 6px;
  padding: 0.35rem 0.7rem;
  cursor: pointer;
  font-size: 0.9rem;
}
.pager button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.pager button:not(:disabled):hover {
  background: #f3f4f6;
}
</style>
