<template>
  <v-container fluid>
    <v-stepper :value="getStep">
      <v-stepper-header>
        <v-stepper-step editable step="1" @click="setStep(1)">
          Заполнение данных
        </v-stepper-step>
        <v-divider />
        <v-stepper-step editable color="green" step="2" @click="setStep(2)">
          Проведение поверки
        </v-stepper-step>
      </v-stepper-header>

      <v-stepper-items>
        <SPMKStep1 />
        <SPMKStep2 />
      </v-stepper-items>
    </v-stepper>
  </v-container>
</template>

<script>
import { mapActions, mapGetters } from "vuex"
import SPMKStep1 from "@/components/SPMKStep1"
import SPMKStep2 from "@/components/SPMKStep2"

export default {
  computed: {
    ...mapGetters(["getStep"]),
  },
  methods: {
    ...mapActions(["setStep"]),
  },

  components: {
    SPMKStep1,
    SPMKStep2,
  },
  // beforeRouteLeave() {
  //   // console.log("help")
  //   // вызывается перед переходом от пути, соответствующего текущему компоненту;
  //   // имеет доступ к контексту экземпляра компонента `this`.
  // },
}
</script>

<style scoped>
.v-stepper__content {
  transition: 0.5s;
}
</style>
