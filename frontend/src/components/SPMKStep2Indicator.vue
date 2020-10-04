<template>
  <fixed-header class="col-12 pl-10 pr-10">
    <div class="fix-header">
      <v-card elevation="7" class="pt-6" dense>
        <v-row dense class="justify-center align-content-center">
          <v-text-field
            class="measurement col-2 pa-2"
            readonly
            label="Измерение"
            :value="0.0025"
            outlined
          ></v-text-field>
          <v-select
            class="col-2 pa-2"
            label="Единицы"
            value="kg/cm²"
            :items="['kg/cm²', 2, 3, 4]"
            outlined
          ></v-select>
        </v-row>
      </v-card>
    </div>
  </fixed-header>
</template>

<script>
import FixedHeader from "vue-fixed-header"

export default {
  name: "SPMKStep2Indicator",
  components: {
    FixedHeader,
    // DeviceConnectionChecker,
  },
}
</script>

<style scoped>
.fix-header.vue-fixed-header--isFixed {
  position: fixed;
  left: 0;
  top: 2.8rem;
  z-index: 5;
}
.measurement {
  font-size: 2.5rem;
}
</style>
