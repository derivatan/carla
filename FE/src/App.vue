<script>
import VehicleList from "./components/VehicleList.vue";
import VehicleOrders from "./components/VehicleOrders.vue";

export default {
  name: "App",
  components: { VehicleList, VehicleOrders },
  data() {
    return {
      selectedVehicle: null,
    };
  },
  methods: {
    selectVehicle(vehicle) {
      this.selectedVehicle = vehicle;
    },
    backToList() {
      this.selectedVehicle = null;
    },
  },
};
</script>

<template>
  <div class="container">
    <h1>Carla</h1>

    <!-- Cache VehicleList so its applied filters survive a trip to the orders
         page. VehicleOrders is excluded so it mounts fresh per vehicle. -->
    <keep-alive include="VehicleList">
      <VehicleOrders
        v-if="selectedVehicle"
        :vehicle="selectedVehicle"
        @back="backToList"
      />
      <VehicleList v-else @select="selectVehicle" />
    </keep-alive>
  </div>
</template>
