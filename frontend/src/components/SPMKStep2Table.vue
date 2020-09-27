<template>
  <v-card class="pa-2 ma-2" elevation="5">
    <v-card-title class="justify-center">MTP-160: № 02315</v-card-title>
    <v-divider></v-divider>
    <v-data-table
      hide-default-footer
      :headers="[
        {
          text: 'Точки',
          sortable: false,
          value: 'dot',
        },
        {
          text: 'Давление kg/cm',
          sortable: false,
          value: 'pressure',
        },
        {
          text: 'Прямой ход',
          sortable: false,
          value: 'upper',
        },

        {
          text: 'Зафиксировать',
          sortable: false,
          value: 'btn',
        },

        {
          text: 'Обратный ход',
          sortable: false,
          value: 'down',
        },
        {
          text: 'Вариация',
          sortable: false,
          value: 'upperError',
        },
        {
          text: 'Погрешность',
          sortable: false,
          value: 'downError',
        },
        {
          text: 'Результат',
          sortable: false,
          value: 'result',
        },
      ]"
      :items="[
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
        {
          dot: 1,
          pressure: 25,
          upper: 25.14,
          upperError: 0.14,
          down: 24.94,
          downError: 0.06,
        },
      ]"
      class="elevation-1"
    >
      <template v-slot:item.result>
        <v-icon color="green">
          mdi-check
        </v-icon>
      </template>

      <template v-slot:item.btn>
        <v-btn @click="hi" icon class="mt-1" color="primary">
          <v-icon>
            mdi-arrow-left
          </v-icon>
        </v-btn>
        <v-btn @click="hi" icon class="mt-1" color="primary">
          <v-icon>
            mdi-arrow-right
          </v-icon>
        </v-btn>
      </template>

      <template v-slot:item.upper="props">
        <v-edit-dialog
          :return-value.sync="props.item.upper"
          cancel-text="Отмена"
          save-text="Изменить"
          large
        >
          <div>{{ props.item.upper }}</div>
          <template v-slot:input>
            <v-text-field
              v-model="props.item.upper"
              label="Введите значение"
              single-line
              autofocus
            ></v-text-field>
          </template>
        </v-edit-dialog>
      </template>
      <template v-slot:item.down="props">
        <v-edit-dialog
          :return-value.sync="props.item.down"
          class="ml-1"
          cancel-text="Отмена"
          save-text="Изменить"
          large
        >
          {{ props.item.down }}
          <template v-slot:input>
            <v-text-field
              v-model="props.item.down"
              label="Введите значение"
              single-line
              autofocus
            ></v-text-field>
          </template>
        </v-edit-dialog>
      </template>
    </v-data-table>
  </v-card>
</template>

<script>
export default {
  name: "SPMKStep2Table",
  methods: {
    hi() {
      console.log(1)
    },
  },
}
</script>

<style>
.v-data-table > .v-data-table__wrapper > table > tbody > tr > td {
  align-content: center;
  font-size: 18px;
}
</style>
