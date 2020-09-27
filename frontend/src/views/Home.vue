<template>
  <v-container>
    <v-row justify="center" align="center" class="ma-auto mt-md-15">
      <v-col cols="12" class="text-center">
        <h1>Привет!</h1>
        <h2>На данный момент в программе есть <b>2500</b> приборов.</h2>
        <h2>У <b>100</b> приборов закончится поверка в этом месяце.</h2>
        <v-col class="justify-space-around mt-md-15 align-end">
          <v-btn bottom class="green col-xs-12 ma-3" x-large to="/spmk"
            >СТАРТ С SPMK-700</v-btn
          >
          <v-btn bottom class="primary col-xs-12 ml-3" x-large to="/settings"
            >НАСТРОЙКИ</v-btn
          >
        </v-col>
      </v-col>
    </v-row>
  </v-container>
</template>

<script>
export default {}
</script>

<style scoped>
h1,
h2 {
  font-family: "Roboto", sans-serif;
  font-weight: lighter;
}
h1 {
  font-size: 4rem;
}
h2 {
  font-size: 2rem;
}
</style>
