<template>
  <v-col class="col-12">
    <v-card elevation="7" class="pa-2">
      <v-tabs v-model="tab" background-color="white" light>
        <v-tab v-for="item in items" :key="item.tab">
          {{ item.tab }}
        </v-tab>
      </v-tabs>

      <v-tabs-items v-model="tab">
        <v-tab-item v-for="item in items" :key="item.tab">
          <v-row>
            <v-col class="col-md-4 col-12">
              <v-autocomplete
                class="pa-2 col-12"
                editable
                hide-no-data
                label="Заводской номер"
                outlined
              ></v-autocomplete>
              <v-autocomplete
                class="pa-2 col-12"
                editable
                hide-no-data
                label="Наименование"
                outlined
              ></v-autocomplete>
              <v-autocomplete
                class="pa-2 col-12"
                editable
                hide-no-data
                label="Позиция"
                outlined
              ></v-autocomplete>
              <v-divider class="d-lg-none"></v-divider>
            </v-col>
            <v-col class="col-12 col-md-4">
              <v-autocomplete
                class="pa-2 col-12"
                editable
                hide-no-data
                label="Владелец"
                outlined
              ></v-autocomplete>
              <v-autocomplete
                class="pa-2 col-12"
                editable
                hide-no-data
                label="Класс точности"
                outlined
              ></v-autocomplete>
              <v-textarea
                class="pa-2 col-12"
                rows="1"
                label="Комментарий"
                outlined
              ></v-textarea>
              <v-divider class="d-lg-none"></v-divider>
            </v-col>
            <v-col class="col-md-4 col-12">
              <v-autocomplete
                class="pa-2"
                editable
                hide-no-data
                label="Предел измерений"
                outlined
              ></v-autocomplete>
              <v-select
                class="pa-2"
                editable
                hide-no-data
                label="Единицы измерений"
                outlined
              ></v-select>
              <v-select
                class="pa-2"
                editable
                hide-no-data
                label="Количество точек"
                outlined
              ></v-select>
              <v-divider class="d-lg-none"></v-divider>
            </v-col>
          </v-row>
        </v-tab-item>
      </v-tabs-items>
    </v-card>
  </v-col>
</template>

<script>
export default {
  data() {
    return {
      tab: null,
      items: [
        { tab: "1", content: "Tab 1 Content" },
        { tab: "2", content: "Tab 2 Content" },
        { tab: "3", content: "Tab 3 Content" },
        { tab: "4", content: "Tab 4 Content" },
      ],
    }
  },
}
</script>

<style></style>
