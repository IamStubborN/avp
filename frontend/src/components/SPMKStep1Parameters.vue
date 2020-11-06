<template>
  <v-col dense class="col-12 col-lg-2 order-md-1 order-lg-2">
    <v-text-field
      label="Дата"
      class="pa-2 col-md-12 col-lg-12"
      v-model="getCurrentDateString"
      disabled
      outlined
    ></v-text-field>
    <validation-provider
      name="Температура"
      rules="required|between:10,50"
      v-slot="{ errors }"
    >
      <v-text-field
        v-model="parameters.temperature"
        class="pa-2 col-md-12 col-lg-12"
        label="Температура"
        suffix="°C"
        autocomplete="off"
        :disabled="IS_DEVICE_CONNECTED('vpg')"
        :error-messages="errors"
        validate-on-blur
        required
        v-mask="'##.#'"
        outlined
      ></v-text-field>
    </validation-provider>
    <validation-provider
      name="Давление"
      rules="required|between:700,800"
      v-slot="{ errors }"
    >
      <v-text-field
        v-model="parameters.pressure"
        class="pa-2 col-md-12 col-lg-12"
        label="Давление"
        autocomplete="off"
        :disabled="IS_DEVICE_CONNECTED('vpg')"
        :error-messages="errors"
        suffix="mm Hg"
        v-mask="'###.#'"
        outlined
      ></v-text-field>
    </validation-provider>
    <validation-provider
      name="Влажность"
      rules="required|between:10,90"
      v-slot="{ errors }"
    >
      <v-text-field
        v-model="parameters.humidity"
        autocomplete="off"
        :disabled="IS_DEVICE_CONNECTED('vpg')"
        class="pa-2 col-md-12 col-lg-12"
        label="Влажность"
        :error-messages="errors"
        v-mask="'##.#'"
        suffix="%"
        outlined
      >
      </v-text-field>
    </validation-provider>
    <v-divider class="d-lg-none"></v-divider>
  </v-col>
</template>

<script>
import { mapGetters } from "vuex"

export default {
  props: {
    parameters: Object,
  },
  computed: {
    ...mapGetters(["getCurrentDateString", "IS_DEVICE_CONNECTED"]),
  },
}
</script>

<style scoped></style>
