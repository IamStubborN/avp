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
            validate-on-blur
            required
            :error-messages="errors"
            hide-no-data
            label="Заводской номер"
            outlined
          ></v-combobox>
        </validation-provider>
        <validation-provider
          name="Наименование"
          rules="required"
          v-slot="{ errors }"
        >
          <v-combobox
            v-model="item.name"
            class="pa-2 col-12"
            :error-messages="errors"
            editable
            value="222"
            hide-no-data
            label="Наименование"
            outlined
          ></v-combobox>
        </validation-provider>
        <validation-provider
          name="Позиция"
          rules="required"
          v-slot="{ errors }"
        >
          <v-combobox
            v-model="item.position"
            class="pa-2 col-12"
            :error-messages="errors"
            editable
            value="222"
            hide-no-data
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
          <v-combobox
            v-model="item.owner"
            class="pa-2 col-12"
            :error-messages="errors"
            editable
            value="222"
            hide-no-data
            label="Владелец"
            outlined
          ></v-combobox>
        </validation-provider>
        <validation-provider
          name="Класс точности"
          rules="required"
          v-slot="{ errors }"
        >
          <v-combobox
            v-model="item.accuracy"
            required
            class="pa-2 col-12"
            :error-messages="errors"
            v-mask="'#.##'"
            editable
            label="Класс точности"
            outlined
          ></v-combobox>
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
          <v-combobox
            v-model="item.limit"
            :error-messages="errors"
            class="pa-2"
            editable
            hide-no-data
            label="Предел измерений"
            outlined
          ></v-combobox>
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
            :items="['kg/cm2']"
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
            :items="[5, 6]"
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
export default {
  props: {
    item: Object,
  },
}
</script>

<style></style>
