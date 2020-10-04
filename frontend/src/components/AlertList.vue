<template>
  <div class="alert text-center ma-2">
    <v-snackbar
      right
      multi-line
      v-model="getAlert.snackbar"
      :color="getAlert.type"
      :value="getAlert.message"
    >
      {{ getAlert.message }}

      <v-icon @click="hideAlert" right>mdi-close</v-icon>
    </v-snackbar>
  </div>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  computed: {
    ...mapGetters(["getAlert"]),
  },
  methods: {
    ...mapActions(["hideAlert"]),
  },
}
</script>

<style scoped></style>
