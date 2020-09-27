<template>
  <v-list-item @click="revertDrawer(false)" :to="item.path">
    <v-list-item-icon>
      <v-icon>{{ item.icon }}</v-icon>
    </v-list-item-icon>
    <v-list-item-content>
      <v-list-item-title>{{ item.name }}</v-list-item-title>
    </v-list-item-content>
  </v-list-item>
</template>

<script>
import { mapActions } from "vuex"

export default {
  props: {
    item: {
      name: String,
      icon: String,
      path: String,
    },
  },
  methods: {
    ...mapActions(["revertDrawer"]),
  },
}
</script>

<style scoped></style>
