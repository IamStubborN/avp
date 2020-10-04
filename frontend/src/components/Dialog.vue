<template>
  <div class="text-center">
    <v-dialog persistent v-model="dialog" width="50rem">
      <v-card>
        <v-card-title class="headline light-green lighten-2">
          {{ data.title }}
        </v-card-title>

        <v-card-text class="pa-5" style="font-size: 1.2rem">
          {{ data.text }}
        </v-card-text>

        <v-divider></v-divider>

        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn color="primary" :to="data.link" text @click="dialog = false">
            Перейти
          </v-btn>

          <v-btn text @click="dialog = false">
            Продолжить
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<script>
export default {
  data() {
    return {
      dialog: true,
    }
  },
  props: {
    data: Object,
  },
}
</script>

<style scoped></style>
