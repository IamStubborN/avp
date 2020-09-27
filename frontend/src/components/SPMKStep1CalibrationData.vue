<template>
  <v-col class="col-12 col-lg-12 order-md-2 order-lg-1">
    <v-row dense>
      <v-select
        class="pa-2 col-lg-6 col-xl-3"
        label="Количество поверяемых приборов"
        :value="1"
        :items="[1, 2, 3, 4]"
        outlined
      ></v-select>
      <v-autocomplete
        editable
        hide-no-data
        class="pa-2 col-lg-6 col-xl-3"
        label="Заводской номер SPMK-700"
        outlined
      ></v-autocomplete>
      <v-select
        label="Диапазон"
        class="pa-2 col-lg-6 col-xl-3"
        suffix="kg/cm²"
        :value="1"
        :items="['0-70', '0-350']"
        outlined
      ></v-select>
      <v-autocomplete
        editable
        hide-no-data
        class="pa-2 col-lg-6 col-xl-3"
        label="Оператор"
        outlined
      ></v-autocomplete>
    </v-row>
    <v-divider class="d-lg-none"></v-divider>
  </v-col>
</template>

<script>
export default {
  name: "SPMKStep1CalibrationData",
}
</script>

<style scoped></style>
