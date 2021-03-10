<template>
  <v-tab-item>
    <v-row>
      <v-col class="col-md-4 col-12">
        <validation-provider
          name="Заводской номер"
          rules="required"
          v-slot="{ errors }"
        >
          <v-combobox
            v-model="item.number"
            class="pa-2 col-12"
            editable
            :items="FILTER_AUTOCOMPLETES('sapphire').numbers"
            :error-messages="errors"
            hide-no-data
            @input="
              LOAD_LATEST_PROTOCOL_BY_NUMBER({
                number: $event,
                type: 'sapphire',
              })
            "
            validate-on-blur
            no-data-text="Нету совпадений"
            label="Заводской номер"
            outlined
          ></v-combobox>
        </validation-provider>
        <validation-provider
          name="Наименование"
          rules="required"
          v-slot="{ errors }"
        >
          <v-autocomplete
            v-model="item.name"
            class="pa-2 col-12"
            :error-messages="errors"
            editable
            :items="GET_ALL_DATA.sapphires.data.map(val => val.name)"
            label="Наименование"
            outlined
          ></v-autocomplete>
        </validation-provider>
        <validation-provider
          name="Позиция"
          rules="required"
          v-slot="{ errors }"
        >
          <v-combobox
            v-model="item.position"
            class="pa-2 col-12"
            editable
            validate-on-blur
            :items="FILTER_AUTOCOMPLETES('sapphire').positions"
            :error-messages="errors"
            hide-no-data
            no-data-text="Нету совпадений"
            label="Позиция"
            outlined
          ></v-combobox>
        </validation-provider>
        <v-divider class="d-lg-none"></v-divider>
      </v-col>
      <v-col class="col-12 col-md-4">
        <validation-provider
          name="Владелец"
          rules="required"
          v-slot="{ errors }"
        >
          <v-select
            v-model="item.owner"
            class="pa-2 col-12"
            :error-messages="errors"
            editable
            :items="GET_ALL_DATA.owners.data.map(val => val.name)"
            hide-no-data
            label="Владелец"
            outlined
          ></v-select>
        </validation-provider>
        <validation-provider
          name="Класс точности"
          rules="required"
          v-slot="{ errors }"
        >
          <v-select
            v-model="item.accuracy"
            required
            class="pa-2 col-12"
            :error-messages="errors"
            v-mask="'#.##'"
            :items="GET_ALL_DATA.accuracies.data.map(val => val.name)"
            editable
            label="Класс точности"
            outlined
          ></v-select>
        </validation-provider>
        <v-textarea
          v-model="item.comment"
          class="pa-2 col-12"
          rows="1"
          auto-grow
          label="Комментарий"
          outlined
        ></v-textarea>
        <v-divider class="d-lg-none"></v-divider>
      </v-col>
      <v-col class="col-md-4 col-12">
        <v-row class="ma-0 pa-0 justify-space-between">
          <v-col class="ma-0 pa-0">
            <validation-provider
              name="Предел измерений"
              rules="required"
              v-slot="{ errors }"
            >
              <v-autocomplete
                v-model="item.limit"
                :error-messages="errors"
                editable
                class="pa-2"
                :items="
                  GET_ALL_DATA.limits.data
                    .filter(val => {
                      if (val.name.includes('0:')) {
                        return val
                      }
                    })
                    .map(val => val.name)
                "
                hide-no-data
                label="Предел измерений"
                outlined
              ></v-autocomplete>
            </validation-provider>
          </v-col>
          <v-col class="pt-2 pb-2">
            <validation-provider
              name="Единицы"
              rules="required"
              v-slot="{ errors }"
            >
              <v-select
                v-model="item.unit"
                :error-messages="errors"
                editable
                :items="['kg/cm²']"
                hide-no-data
                label="Единицы"
                outlined
              ></v-select>
            </validation-provider>
          </v-col>
        </v-row>

        <validation-provider
          name="Выходной сигнал"
          rules="required"
          v-slot="{ errors }"
        >
          <v-autocomplete
            v-model="item.output"
            :error-messages="errors"
            editable
            class="pa-2"
            suffix="mA"
            :items="['0-5', '4-20', '0-20', '5-0', '20-4', '20-0']"
            hide-no-data
            label="Выходной сигнал"
            outlined
          ></v-autocomplete>
        </validation-provider>

        <v-row class="ma-0 pa-0 justify-space-between">
          <v-col class="ma-0 pa-0">
            <validation-provider
              name="Точки"
              rules="required"
              v-slot="{ errors }"
            >
              <v-select
                v-model="item.points"
                :error-messages="errors"
                editable
                class="pa-2"
                :items="[4, 5, 6]"
                hide-no-data
                label="Точки"
                outlined
              ></v-select>
            </validation-provider>
          </v-col>
          <v-col class="ma-0 pa-0">
            <validation-provider
              name="Поверка"
              rules="required"
              v-slot="{ errors }"
            >
              <v-select
                v-model="item.next"
                :error-messages="errors"
                editable
                :items="['1 год', '2 года', '3 года']"
                hide-no-data
                class="pa-2"
                label="Следующая поверка через"
                outlined
              ></v-select>
            </validation-provider>
          </v-col>
        </v-row>
        <v-divider class="d-lg-none"></v-divider>
      </v-col> </v-row
  ></v-tab-item>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  props: {
    item: Object,
  },

  methods: {
    ...mapActions(["LOAD_LATEST_PROTOCOL_BY_NUMBER"]),
  },

  computed: {
    ...mapGetters(["GET_ALL_DATA", "FILTER_AUTOCOMPLETES"]),
  },
}
</script>

<style scoped></style>
