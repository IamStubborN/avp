<template>
  <div>
    <SettingsListItem
      v-for="(item, index) in getSettings"
      v-bind:item="item"
      :key="index"
    ></SettingsListItem>
  </div>
</template>

<script>
import SettingsListItem from "@/components/SettingsListItem"
import { mapActions, mapGetters } from "vuex"

export default {
  components: { SettingsListItem },
  mounted() {
    this.setupAvailablePorts()
    this.loadSettings()
  },
  computed: {
    ...mapGetters(["getSettings"]),
  },
  methods: {
    ...mapActions(["setupAvailablePorts", "loadSettings"]),
  },
}
</script>

<style scoped></style>
