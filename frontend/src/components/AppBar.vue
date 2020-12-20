<template>
  <div>
    <v-navigation-drawer
      disable-resize-watcher
      v-model="drawer"
      clipped
      absolute
      temporary
      fixed
      app
    >
      <AppBarList />
    </v-navigation-drawer>
    <v-app-bar short dark color="primary" app fixed clipped-left>
      <v-app-bar-nav-icon @click.stop="drawer = !drawer" />
      <v-toolbar-title>
        <router-link to="/" class="headline toolbar-title">
          AVP-01
        </router-link>
      </v-toolbar-title>
    </v-app-bar>
  </div>
</template>

<script>
import AppBarList from "@/components/AppBarList"

export default {
  data() {
    return {
      drawer: false,
    }
  },
  components: { AppBarList },
}
</script>

<style scoped>
.toolbar-title {
  color: white;
  text-decoration: none;
}
</style>
