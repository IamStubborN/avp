<template>
  <v-col>
    <v-chip
      large
      label
      :color="setColor"
      class="mb-5 mr-5 col-sm-4 col-md-2 col-lg-2"
      text-color="black"
    >
      <v-avatar left>
        <v-icon>mdi-alpha-s-box</v-icon>
      </v-avatar>
      SPMK-700
    </v-chip>
    <v-chip
      large
      label
      color="yellow darken-2"
      class="mb-5 col-sm-4 col-md-2 col-lg-2"
      text-color="black"
    >
      <v-avatar left>
        <v-icon>mdi-alpha-b-box</v-icon>
      </v-avatar>
      ВПЖ-1000
    </v-chip>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  methods: {
    ...mapActions(["CHECK_SPMK_SETTINGS", "loadSettings"]),
  },

  computed: {
    ...mapGetters(["IS_SPMK_SETUP", "IS_SPMK_CONNECTED"]),
    setColor() {
      if (this.IS_SPMK_CONNECTED) {
        return "green"
      }

      return "yellow darken-2"
    },
  },

  name: "DeviceConnectionChecker",
}
</script>

<style scoped></style>
