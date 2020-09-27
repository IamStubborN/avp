<template>
  <v-col dense class="col-12 col-lg-2 order-md-1 order-lg-2">
    <v-text-field
      label="Дата"
      class="pa-2 col-md-12 col-lg-12"
      outlined
    ></v-text-field>
    <v-text-field
      class="pa-2 col-md-12 col-lg-12"
      label="Температура"
      suffix="°C"
      outlined
    ></v-text-field>
    <v-text-field
      class="pa-2 col-md-12 col-lg-12"
      label="Давление"
      suffix="mm Hg"
      outlined
    ></v-text-field>
    <v-text-field
      class="pa-2 col-md-12 col-lg-12"
      label="Влажность"
      suffix="%"
      outlined
    >
    </v-text-field>
    <v-divider class="d-lg-none"></v-divider>
  </v-col>
</template>

<script>
export default {
  name: "SPMKStep1Header",
}
</script>

<style scoped></style>
