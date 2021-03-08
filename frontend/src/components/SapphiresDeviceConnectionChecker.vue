<template>
  <v-col class="col-12 col-sm-6">
    <v-btn
      large
      :loading="IS_DEVICE_CHECKING('additel')"
      label
      @click="connect('additel')"
      :color="this.IS_DEVICE_CONNECTED('additel') ? 'green' : 'warning'"
      class="mr-5"
      text-color="black"
    >
      <v-icon>mdi-alpha-a-box</v-icon>
      Additel ADT780
    </v-btn>
    <v-btn
      large
      :loading="IS_DEVICE_CHECKING('ek')"
      label
      @click="connect('ek')"
      :color="this.IS_DEVICE_CONNECTED('ek') ? 'green' : 'warning'"
      class="mr-5"
      text-color="black"
    >
      <v-icon>mdi-alpha-e-box</v-icon>
      EK-04-USB
    </v-btn>
    <v-btn
      large
      label
      text-color="white"
      :loading="IS_DEVICE_CHECKING('vpg')"
      @click="connect('vpg')"
      class="mr-5"
      :color="this.IS_DEVICE_CONNECTED('vpg') ? 'green' : 'warning'"
    >
      <v-icon>mdi-alpha-b-box</v-icon>
      ВПЖ-117
    </v-btn>
    <v-btn
      large
      label
      text-color="white"
      :loading="IS_DEVICE_CHECKING('rongta')"
      @click="connect('rongta')"
      :color="this.IS_DEVICE_CONNECTED('rongta') ? 'green' : 'warning'"
    >
      <v-icon>mdi-alpha-r-box</v-icon>
      Rongta RP 500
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
  },
}
</script>

<style scoped></style>
