<template>
  <v-list dense>
    <AppBarListItem
      v-for="(item, index) in list"
      v-bind:item="item"
      :key="index"
    ></AppBarListItem>
  </v-list>
</template>

<script>
import AppBarListItem from "@/components/AppBarListItem"

export default {
  components: { AppBarListItem },
  data() {
    return {
      list: [
        {
          icon: "mdi-gauge",
          name: "Манометры",
          path: "/manometers",
        },
        {
          icon: "mdi-golf-tee",
          name: "Сафиры",
          path: "/sapphires",
        },
        {
          icon: "mdi-account-cog",
          name: "Заполнение данных",
          path: "/data",
        },
        {
          icon: "mdi-view-list",
          name: "Протоколы",
          path: "/protocols",
        },
        {
          icon: "mdi-cog",
          name: "Настройки",
          path: "/settings",
        },
      ],
    }
  },
}
</script>

<style scoped></style>
