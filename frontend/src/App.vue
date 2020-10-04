<template>
  <v-app id="inspire">
    <AppBar />
    <v-main>
      <AlertList />
      <transition name="scroll-x-transition" mode="out-in" appear>
        <router-view />
      </transition>
    </v-main>
  </v-app>
</template>

<script>
import AppBar from "@/components/AppBar"
import AlertList from "@/components/AlertList"

export default {
  components: {
    AlertList,
    AppBar,
  },
}
</script>

<style lang="scss"></style>
