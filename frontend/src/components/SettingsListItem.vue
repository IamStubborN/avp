<template>
  <v-select
    :label="item.label"
    :placeholder="item.placeholder"
    :value="item.value"
    :items="item.list"
    @change="setup(item, $event)"
    outlined
  ></v-select>
</template>

<script>
import { mapActions } from "vuex"

export default {
  props: {
    item: {
      value: String,
      placeholder: String,
      list: Array,
      label: String,
    },
  },

  methods: {
    ...mapActions(["setupBaudRate", "setupComPort", "setupAddress"]),

    setup({ label }, e) {
      console.log(label, e)
      switch (label) {
        case "Скорость соединения":
          this.setupBaudRate(e)
          break
        case "COM-Порт":
          this.setupComPort(e)
          break
        default:
          this.setupAddress(e)
      }
    },
  },
}
</script>

<style scoped></style>
