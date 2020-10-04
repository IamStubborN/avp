<template>
  <div>
    <v-navigation-drawer
      disable-resize-watcher
      :value="getDrawerState"
      clipped
      absolute
      temporary
      fixed
      app
    >
      <AppBarList />
    </v-navigation-drawer>
    <v-app-bar short dark color="primary" app fixed clipped-left>
      <v-app-bar-nav-icon @click.stop="revertDrawer(!getDrawerState)" />
      <v-toolbar-title @click.stop="revertDrawer(false)">
        <router-link to="/" class="headline toolbar-title">
          AVP-01
        </router-link>
      </v-toolbar-title>
    </v-app-bar>
  </div>
</template>

<script>
import { mapGetters, mapActions } from "vuex"
import AppBarList from "@/components/AppBarList"

export default {
  components: { AppBarList },
  computed: {
    ...mapGetters(["getDrawerState"]),
  },
  methods: {
    ...mapActions(["revertDrawer"]),
  },
}
</script>

<style scoped>
.toolbar-title {
  color: white;
  text-decoration: none;
}
</style>
