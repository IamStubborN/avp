<template>
  <v-app id="inspire">
    <AppBar />
    <v-main>
      <AlertList />
      <transition name="scroll-x-transition" mode="out-in" appear>
        <keep-alive>
          <router-view />
        </keep-alive>
      </transition>
    </v-main>
  </v-app>
</template>

<script>
import AppBar from "@/components/AppBar"
import AlertList from "@/components/AlertList"
import { mapActions } from "vuex"

export default {
  components: {
    AlertList,
    AppBar,
  },
  methods: {
    ...mapActions(["subscribeAlerts"]),
  },
}
</script>

<style lang="scss"></style>
