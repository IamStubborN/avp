<template>
  <v-col class="col-12 col-lg-12 order-md-2 order-lg-1">
    <v-row dense>
      <v-select
        class="pa-2 col-lg-6 col-xl-3"
        label="Количество поверяемых приборов"
        :value="GET_DEVICE_COUNT"
        @change="SET_DEVICE_COUNT"
        :items="[1, 2, 3, 4, 5, 6, 7, 8]"
        outlined
      ></v-select>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        rules="required"
        name="Заводской номер SPMK-700"
        v-slot="{ errors }"
      >
        <v-combobox
          v-model="data.spmkNumber"
          :error-messages="errors"
          editable
          hide-no-data
          label="Заводской номер SPMK-700"
          outlined
        ></v-combobox>
      </validation-provider>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        name="Диапазон"
        rules="required"
        v-slot="{ errors }"
      >
        <v-select
          v-model="data.spmkLimit"
          :error-messages="errors"
          label="Диапазон"
          suffix="kg/cm²"
          :items="['0-70', '0-300']"
          outlined
        ></v-select>
      </validation-provider>
      <validation-provider
        class="pa-2 col-lg-6 col-xl-3"
        name="Оператор"
        rules="required"
        v-slot="{ errors }"
      >
        <v-combobox
          v-model="data.operator"
          :error-messages="errors"
          editable
          hide-no-data
          label="Оператор"
          outlined
        ></v-combobox>
      </validation-provider>
    </v-row>
    <v-divider class="d-lg-none"></v-divider>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  mounted() {
    this.SET_DEVICE_COUNT(1)
  },

  props: {
    data: Object,
  },

  computed: {
    ...mapGetters(["GET_DEVICE_COUNT"]),
  },

  methods: {
    ...mapActions(["SET_DEVICE_COUNT", "SET_CURRENT_TAB"]),
  },
}
</script>

<style scoped></style>
