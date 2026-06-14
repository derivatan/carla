<script>
import { fetchData } from "../api.js";

export default {
  name: "VehicleOrders",
  props: {
    vehicle: {
      type: Object,
      required: true,
    },
  },
  emits: ["back"],
  data() {
    return {
      orders: [],
      loading: true,
      error: null,
    };
  },
  computed: {
    vehicleName() {
      return [this.vehicle.make, this.vehicle.model].filter(Boolean).join(" ");
    },
  },
  async mounted() {
    try {
      const id = encodeURIComponent(this.vehicle.vehicleId);
      this.orders = (await fetchData(`/api/v1/vehicles/${id}/orders`)) ?? [];
    } catch (err) {
      this.error = err.message;
    } finally {
      this.loading = false;
    }
  },
  methods: {
    formatPrice(price) {
      return new Intl.NumberFormat().format(price);
    },
    formatDate(value) {
      const date = new Date(value);
      return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString();
    },
    formatNumber(value) {
      return value == null ? "—" : new Intl.NumberFormat().format(value);
    },
  },
};
</script>

<template>
  <div>
    <button class="back" @click="$emit('back')">← Back to vehicles</button>
    <p class="subtitle">
      Orders for <strong>{{ vehicleName }}</strong>
      <span v-if="vehicle.version"> · {{ vehicle.version }}</span>
    </p>

    <div class="card">
      <div v-if="loading" class="state">Loading orders…</div>
      <div v-else-if="error" class="state error">Failed to load orders: {{ error }}</div>
      <div v-else-if="orders.length === 0" class="state">No orders for this vehicle.</div>
      <table v-else>
        <thead>
          <tr>
            <th>Order ID</th>
            <th>Date</th>
            <th>Status</th>
            <th>Price</th>
            <th>Mileage (km)</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="order in orders" :key="order.orderId">
            <td>{{ order.orderId }}</td>
            <td>{{ formatDate(order.orderDate) }}</td>
            <td><span class="badge" :class="order.status">{{ order.status }}</span></td>
            <td>{{ formatPrice(order.price) }}</td>
            <td>{{ formatNumber(order.mileageKilometers) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
