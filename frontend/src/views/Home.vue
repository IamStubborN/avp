<template>
  <v-container>
    <v-row justify="center" align="center" class="ma-auto mt-md-15">
      <v-col cols="12" class="text-center">
        <h1>Привет!</h1>
        <h2 v-if="GET_COUNTS.overall">
          На данный момент в программе
          <v-chip
            style="font-size: 30px"
            large
            label
            to="/protocols"
            class="ma-2"
            color="primary"
            outlined
          >
            <v-icon left>
              mdi-view-list
            </v-icon>
            {{ GET_COUNTS.overall }}
          </v-chip>
          протоколов.
        </h2>

        <h2 class="mt-3" v-if="GET_COUNTS.expiration_count">
          У
          <v-chip
            style="font-size: 30px"
            large
            label
            @click="expirationDevices"
            class="ma-2"
            color="red accent-4"
            outlined
          >
            <v-icon left>
              mdi-fire
            </v-icon>
            {{ GET_COUNTS.expiration_count }}
          </v-chip>
          СИТ закончится поверка в этом месяце.
        </h2>
        <h2 class="mt-3" v-else>
          В текущем месяце нету СИТ с просроченной поверкой.
        </h2>
        <v-col class="justify-space-around mt-md-15 align-end">
          <v-btn bottom class="green col-xs-12 ma-3" x-large to="/manometers"
            >Манометры</v-btn
          >
          <v-btn bottom class="green col-xs-12 ma-3" x-large to="/sapphires"
            >Сафиры</v-btn
          >
          <v-btn bottom class="primary col-xs-12 ml-3" x-large to="/settings"
            >Настройки</v-btn
          >
        </v-col>
      </v-col>
    </v-row>
  </v-container>
</template>

<script>
import { mapActions, mapGetters } from "vuex"

export default {
  mounted() {
    this.LOAD_COUNTS()
  },
  methods: {
    expirationDevices() {
      this.SET_EXPIRATION_FILTER()
      this.$router.push("/protocols")
    },
    ...mapActions(["LOAD_COUNTS", "SET_EXPIRATION_FILTER"]),
  },
  computed: {
    ...mapGetters(["GET_COUNTS"]),
  },
}
</script>

<style scoped>
h1,
h2 {
  font-weight: lighter;
}

h2 .btn {
  font-size: 24px;
}

h1 {
  font-size: 4rem;
}
h2 {
  font-size: 2rem;
}
</style>
