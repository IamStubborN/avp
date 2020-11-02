<template>
  <v-col class="col-12 col-sm-6">
    <v-chip
      large
      label
      @click="connect"
      :color="setColor"
      class=" mr-5"
      text-color="black"
    >
      <v-avatar left>
        <v-icon>mdi-alpha-s-box</v-icon>
      </v-avatar>
      SPMK-700
    </v-chip>
    <v-chip large label color="yellow darken-2" text-color="black">
      <v-avatar left>
        <v-icon>mdi-alpha-b-box</v-icon>
      </v-avatar>
      ВПЖ-117-5
    </v-chip>
  </v-col>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  methods: {
    ...mapActions(["CHECK_SPMK_SETTINGS", "DISCONNECT_SPMK", "loadSettings"]),
    connect() {
      if (this.IS_SPMK_CONNECTED) {
        this.DISCONNECT_SPMK()
      } else {
        this.CHECK_SPMK_SETTINGS()
      }
    },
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
}
</script>

<style scoped></style>
