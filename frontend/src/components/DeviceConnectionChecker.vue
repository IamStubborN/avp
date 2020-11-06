<template>
  <v-col class="col-12 col-sm-6">
    <v-btn
      large
      :loading="IS_DEVICE_CHECKING('spmk')"
      label
      @click="connect('spmk')"
      :color="SET_SPMK_COLOR"
      class="mr-5"
      text-color="black"
    >
      <v-icon>mdi-alpha-s-box</v-icon>
      SPMK-700
    </v-btn>
    <v-btn
      large
      label
      text-color="white"
      :loading="IS_DEVICE_CHECKING('vpg')"
      @click="connect('vpg')"
      :color="SET_VPG_COLOR"
    >
      <v-icon>mdi-alpha-b-box</v-icon>
      ВПЖ-117
    </v-btn>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  methods: {
    ...mapActions(["CHECK_SETTINGS", "DISCONNECT_DEVICE"]),
    connect(type) {
      if (this.IS_DEVICE_CONNECTED(type)) {
        this.DISCONNECT_DEVICE(type)
      } else {
        this.CHECK_SETTINGS(type)
      }
    },
  },

  computed: {
    ...mapGetters(["IS_DEVICE_CONNECTED", "IS_DEVICE_CHECKING"]),
    SET_SPMK_COLOR() {
      if (this.IS_DEVICE_CONNECTED("spmk")) {
        return "green"
      }

      return "warning"
    },

    SET_VPG_COLOR() {
      if (this.IS_DEVICE_CONNECTED("vpg")) {
        return "green"
      }

      return "warning"
    },
  },
}
</script>

<style scoped></style>
