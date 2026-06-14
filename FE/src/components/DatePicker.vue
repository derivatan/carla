<script>
// Library-free date picker. Emits / accepts an ISO "YYYY-MM-DD" string (or "").
const WEEKDAYS = ["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"];
const MONTHS = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];

function pad(n) {
  return String(n).padStart(2, "0");
}

function toISO(year, month, day) {
  return `${year}-${pad(month + 1)}-${pad(day)}`;
}

function parseISO(value) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return null;
  const [y, m, d] = value.split("-").map(Number);
  const date = new Date(y, m - 1, d);
  // Reject overflow like 2024-02-31.
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return null;
  }
  return date;
}

export default {
  name: "DatePicker",
  props: {
    modelValue: { type: String, default: "" },
    placeholder: { type: String, default: "YYYY-MM-DD" },
    invalid: { type: Boolean, default: false },
  },
  emits: ["update:modelValue"],
  data() {
    const parsed = parseISO(this.modelValue);
    const ref = parsed ?? new Date();
    return {
      weekdays: WEEKDAYS,
      open: false,
      // The month currently shown in the calendar grid.
      viewYear: ref.getFullYear(),
      viewMonth: ref.getMonth(),
    };
  },
  computed: {
    monthLabel() {
      return `${MONTHS[this.viewMonth]} ${this.viewYear}`;
    },
    selectedDate() {
      return parseISO(this.modelValue);
    },
    weeks() {
      const first = new Date(this.viewYear, this.viewMonth, 1);
      // JS getDay(): 0=Sun..6=Sat. Shift so Monday is the first column.
      const lead = (first.getDay() + 6) % 7;
      const start = new Date(this.viewYear, this.viewMonth, 1 - lead);
      const today = new Date();
      const todayKey = toISO(today.getFullYear(), today.getMonth(), today.getDate());

      const weeks = [];
      const cursor = start;
      for (let w = 0; w < 6; w += 1) {
        const days = [];
        for (let d = 0; d < 7; d += 1) {
          const iso = toISO(cursor.getFullYear(), cursor.getMonth(), cursor.getDate());
          days.push({
            iso,
            day: cursor.getDate(),
            outside: cursor.getMonth() !== this.viewMonth,
            today: iso === todayKey,
            selected: iso === this.modelValue,
          });
          cursor.setDate(cursor.getDate() + 1);
        }
        weeks.push(days);
      }
      return weeks;
    },
  },
  watch: {
    modelValue(value) {
      // Keep the grid in sync when the value changes from the outside / typing.
      const parsed = parseISO(value);
      if (parsed) {
        this.viewYear = parsed.getFullYear();
        this.viewMonth = parsed.getMonth();
      }
    },
  },
  beforeUnmount() {
    document.removeEventListener("click", this.onDocumentClick, true);
  },
  methods: {
    onInput(event) {
      this.$emit("update:modelValue", event.target.value.trim());
    },
    toggle() {
      this.open ? this.close() : this.openCalendar();
    },
    openCalendar() {
      const parsed = this.selectedDate;
      if (parsed) {
        this.viewYear = parsed.getFullYear();
        this.viewMonth = parsed.getMonth();
      }
      this.open = true;
      document.addEventListener("click", this.onDocumentClick, true);
    },
    close() {
      this.open = false;
      document.removeEventListener("click", this.onDocumentClick, true);
    },
    onDocumentClick(event) {
      if (!this.$el.contains(event.target)) {
        this.close();
      }
    },
    prevMonth() {
      if (this.viewMonth === 0) {
        this.viewMonth = 11;
        this.viewYear -= 1;
      } else {
        this.viewMonth -= 1;
      }
    },
    nextMonth() {
      if (this.viewMonth === 11) {
        this.viewMonth = 0;
        this.viewYear += 1;
      } else {
        this.viewMonth += 1;
      }
    },
    pick(day) {
      this.$emit("update:modelValue", day.iso);
      this.close();
    },
    clear() {
      this.$emit("update:modelValue", "");
      this.close();
    },
  },
};
</script>

<template>
  <div class="datepicker">
    <div class="field">
      <input
        :value="modelValue"
        @input="onInput"
        @focus="openCalendar"
        type="text"
        inputmode="numeric"
        class="date-input"
        :class="{ invalid }"
        :placeholder="placeholder"
        autocomplete="off"
      />
      <button
        type="button"
        class="toggle"
        aria-label="Open calendar"
        @click="toggle"
      >
        📅
      </button>
    </div>

    <div v-if="open" class="calendar" role="dialog">
      <div class="header">
        <button type="button" tabindex="-1" class="nav" aria-label="Previous month" @click="prevMonth">‹</button>
        <span class="month">{{ monthLabel }}</span>
        <button type="button" tabindex="-1" class="nav" aria-label="Next month" @click="nextMonth">›</button>
      </div>
      <div class="grid">
        <span v-for="wd in weekdays" :key="wd" class="weekday">{{ wd }}</span>
        <template v-for="(week, wi) in weeks" :key="wi">
          <button
            v-for="day in week"
            :key="day.iso"
            type="button"
            tabindex="-1"
            class="day"
            :class="{ outside: day.outside, today: day.today, selected: day.selected }"
            @click="pick(day)"
          >
            {{ day.day }}
          </button>
        </template>
      </div>
      <div class="footer">
        <button type="button" tabindex="-1" class="clear" @click="clear">Clear</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.datepicker {
  position: relative;
  display: inline-block;
}
.field {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.date-input {
  width: 8.5rem;
  padding: 0.45rem 1.9rem 0.45rem 0.6rem;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 0.9rem;
}
.date-input:focus {
  outline: none;
  border-color: #2563eb;
}
.date-input.invalid {
  border-color: #b91c1c;
}
.toggle {
  position: absolute;
  right: 0.35rem;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 0.9rem;
  line-height: 1;
  padding: 0.2rem;
}
.calendar {
  position: absolute;
  top: calc(100% + 0.35rem);
  left: 0;
  z-index: 20;
  width: 16rem;
  padding: 0.6rem;
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.12);
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.5rem;
}
.month {
  font-weight: 600;
  font-size: 0.9rem;
  color: #1a1a2e;
}
.nav {
  border: 1px solid #d1d5db;
  background: #fff;
  border-radius: 6px;
  width: 1.7rem;
  height: 1.7rem;
  cursor: pointer;
  font-size: 1rem;
  line-height: 1;
}
.nav:hover {
  background: #f3f4f6;
}
.grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 2px;
}
.weekday {
  text-align: center;
  font-size: 0.7rem;
  font-weight: 600;
  color: #9ca3af;
  padding: 0.25rem 0;
}
.day {
  border: none;
  background: transparent;
  border-radius: 6px;
  padding: 0.4rem 0;
  cursor: pointer;
  font-size: 0.85rem;
  color: #1a1a2e;
}
.day:hover {
  background: #eff6ff;
}
.day.outside {
  color: #cbd5e1;
}
.day.today {
  font-weight: 700;
  color: #2563eb;
}
.day.selected {
  background: #2563eb;
  color: #fff;
}
.footer {
  margin-top: 0.5rem;
  text-align: right;
}
.clear {
  border: none;
  background: transparent;
  color: #6b7280;
  cursor: pointer;
  font-size: 0.8rem;
}
.clear:hover {
  color: #b91c1c;
}
</style>
