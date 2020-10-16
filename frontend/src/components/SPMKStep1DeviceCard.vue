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
            :items="['1', '2', '3', '4', '5']"
            :error-messages="errors"
            hide-no-data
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
            :items="GET_ALL_DATA.devices.data.map(val => val.name)"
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
            :items="['1', '2', '3', '4', '5']"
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
        <validation-provider
          name="Предел измерений"
          rules="required"
          v-slot="{ errors }"
        >
          <v-autocomplete
            v-model="item.limit"
            :error-messages="errors"
            class="pa-2"
            editable
            :items="GET_ALL_DATA.limits.data.map(val => val.name)"
            hide-no-data
            label="Предел измерений"
            outlined
          ></v-autocomplete>
        </validation-provider>
        <validation-provider
          name="Единицы измерений"
          rules="required"
          v-slot="{ errors }"
        >
          <v-select
            v-model="item.unit"
            :error-messages="errors"
            class="pa-2"
            editable
            :items="[
              'kg/cm²',
              'bar',
              'mbar',
              'MPa',
              'KPa',
              'pa',
              'mmH₂O',
              'mmHg',
              'inHg',
              'inH₂O',
              'psi',
            ]"
            hide-no-data
            label="Единицы измерений"
            outlined
          ></v-select>
        </validation-provider>
        <validation-provider
          name="Количество точек"
          rules="required"
          v-slot="{ errors }"
        >
          <v-select
            v-model="item.points"
            :error-messages="errors"
            class="pa-2"
            editable
            :items="[3, 4, 5, 6, 7, 8]"
            hide-no-data
            label="Количество точек"
            outlined
          ></v-select>
        </validation-provider>
        <v-divider class="d-lg-none"></v-divider>
      </v-col> </v-row
  ></v-tab-item>
</template>

<script>
import { mapGetters } from "vuex"

export default {
  props: {
    item: Object,
  },

  computed: {
    ...mapGetters(["GET_ALL_DATA"]),
  },
}
</script>

<style></style>
