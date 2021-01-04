<template>
  <div>
    <v-row class="ma-7">
      <v-col>
        <v-autocomplete
          v-model="GET_FILTER.numbers"
          chips
          autofocus
          deletable-chips
          multiple
          clearable
          solo
          :search-input.sync="numberSearch"
          @input="numberSearch = ''"
          @change="
            RESET_PAGE()
            LOAD_PROTOCOLS()
          "
          :items="GET_AUTOCOMPLETES.numbers"
          label="Заводской номер"
          hide-details
        ></v-autocomplete>
      </v-col>
      <v-col>
        <v-autocomplete
          v-model="GET_FILTER.positions"
          chips
          deletable-chips
          clearable
          multiple
          solo
          label="Позиция"
          :search-input.sync="positionSearch"
          @input="positionSearch = ''"
          @change="
            RESET_PAGE()
            LOAD_PROTOCOLS()
          "
          :items="GET_AUTOCOMPLETES.positions"
          hide-details
        ></v-autocomplete>
      </v-col>

      <v-col>
        <v-select
          v-model="GET_FILTER.owners"
          solo
          chips
          deletable-chips
          clearable
          multiple
          label="Владелец"
          :search-input.sync="ownersSearch"
          @input="ownersSearch = ''"
          @change="
            RESET_PAGE()
            LOAD_PROTOCOLS()
          "
          :items="['РУД-1', 'РУД-2', 'РУД-3', 'РУД-4']"
          hide-details
        ></v-select>
      </v-col>

      <v-col>
        <v-menu
          v-model="menu1"
          :close-on-content-click="false"
          :nudge-right="40"
          transition="scale-transition"
          offset-y
          min-width="290px"
        >
          <template v-slot:activator="{ on, attrs }">
            <v-text-field
              solo
              clearable
              v-model="dateRangeText"
              @click:clear="
                SET_FILTER_DATES([])
                LOAD_PROTOCOLS()
              "
              :show-current="new Date()"
              label="Даты поверки"
              append-icon="mdi-calendar"
              readonly
              v-bind="attrs"
              v-on="on"
            ></v-text-field>
          </template>
          <v-date-picker
            v-model="GET_FILTER.dates"
            no-title
            scrollable
            @input="
              RESET_PAGE()
              LOAD_PROTOCOLS()
            "
            range
            first-day-of-week="1"
          >
          </v-date-picker>
        </v-menu>
      </v-col>
      <v-col>
        <v-menu
          v-model="menu2"
          :close-on-content-click="false"
          :nudge-right="40"
          transition="scale-transition"
          offset-y
          min-width="290px"
        >
          <template v-slot:activator="{ on, attrs }">
            <v-text-field
              solo
              clearable
              v-model="nextCalRangeText"
              @click:clear="
                SET_FILTER_NEXT_CAL_DATES([])
                LOAD_PROTOCOLS()
              "
              :show-current="new Date()"
              label="Даты след. поверки"
              append-icon="mdi-calendar"
              readonly
              v-bind="attrs"
              v-on="on"
            ></v-text-field>
          </template>
          <v-date-picker
            v-model="GET_FILTER.next_cal_dates"
            no-title
            scrollable
            @input="
              RESET_PAGE()
              LOAD_PROTOCOLS()
            "
            range
            first-day-of-week="1"
          >
          </v-date-picker>
        </v-menu>
      </v-col>
    </v-row>
    <v-card elevation="12" class="ml-8 mr-8 pa-3">
      <v-data-table
        @update:options="setPagination($event)"
        :page="GET_FILTER.page"
        :footer-props="{
          'show-first-last-page': true,
          'show-current-page': true,
          'items-per-page-options': [10, 20, 30, 50, 100],
        }"
        no-data-text="Протоколы не найдены"
        :server-items-length="GET_COUNTS.count"
        :headers="headers"
        :items.sync="GET_PROTOCOLS"
      >
        <template v-slot:item.actions="{ item }">
          <v-btn icon @click="GENERATE_EXCEL(item.id)">
            <v-icon color="green darken-3">
              mdi-file-excel-outline
            </v-icon>
          </v-btn>
          <v-btn v-if="item.result" icon @click="PRINT_TAG(item.id)">
            <v-icon color="grey darken-3">
              mdi-printer
            </v-icon>
          </v-btn>
        </template>
        <template v-slot:item.result="{ item }">
          <v-icon color="green" v-if="item.result">
            mdi-check
          </v-icon>
          <v-icon color="red" v-else>
            mdi-close
          </v-icon>
        </template>
      </v-data-table>
    </v-card>
    <v-fab-transition>
      <v-btn
        @click="topScroll"
        v-show="scrollPosition > 100"
        color="light green"
        class="mb-15 mr-10"
        fab
        dark
        bottom
        right
        fixed
      >
        <v-icon>mdi-arrow-up</v-icon>
      </v-btn>
    </v-fab-transition>
  </div>
</template>

<script>
import { mapGetters, mapActions } from "vuex"

export default {
  beforeRouteLeave(to, from, next) {
    this.CLEAR_FILTER()
    next()
  },
  created() {
    this.LOAD_COUNTS()
  },
  async mounted() {
    window.addEventListener("scroll", this.updateScroll)
    await this.LOAD_AUTOCOMPLETES()
    // await this.LOAD_PROTOCOLS()
  },
  methods: {
    updateScroll() {
      this.scrollPosition = window.scrollY
    },
    topScroll() {
      this.scrollPosition = 0
      window.scrollTo(0, 0)
    },
    setPagination(options) {
      this.SET_PAGINATION(options)
      this.LOAD_PROTOCOLS()
    },
    ...mapActions([
      "LOAD_PROTOCOLS",
      "SET_FILTER_DATES",
      "SET_PAGINATION",
      "LOAD_AUTOCOMPLETES",
      "LOAD_COUNTS",
      "CLEAR_FILTER",
      "GENERATE_EXCEL",
      "RESET_PAGE",
      "SET_FILTER_NEXT_CAL_DATES",
      "PRINT_TAG",
    ]),
  },
  data() {
    return {
      scrollPosition: 0,
      numberSearch: "",
      positionSearch: "",
      ownersSearch: "",
      menu1: null,
      menu2: null,
      headers: [
        {
          text: "Номер",
          align: "center",
          sortable: false,
          value: "number",
        },
        {
          text: "Наименование",
          sortable: false,
          align: "center",
          value: "name",
        },
        {
          text: "Позиция",
          sortable: false,
          align: "center",
          value: "position",
        },
        {
          text: "Владелец",
          sortable: false,
          align: "center",
          value: "owner",
        },
        {
          text: "Класс точности",
          sortable: false,
          align: "center",
          value: "accuracy",
        },
        {
          text: "Предел измерения",
          sortable: false,
          align: "center",
          value: "limit",
        },
        {
          text: "Единицы",
          sortable: false,
          align: "center",
          value: "unit",
        },
        {
          text: "Оператор",
          sortable: false,
          align: "center",
          value: "operator",
        },
        {
          text: "Результат",
          align: "center",
          sortable: false,
          value: "result",
        },
        {
          text: "Дата поверки",
          align: "center",
          sortable: false,
          value: "date",
        },
        {
          text: "Дата след. поверки",
          align: "center",
          sortable: false,
          value: "next_calibration",
        },
        {
          text: "Действия",
          align: "center",
          sortable: false,
          value: "actions",
        },
      ],
    }
  },
  computed: {
    ...mapGetters([
      "GET_PROTOCOLS",
      "GET_FILTER",
      "GET_AUTOCOMPLETES",
      "GET_COUNTS",
    ]),
    dateRangeText: {
      set() {},
      get() {
        const dates = []
        // eslint-disable-next-line no-restricted-syntax
        for (const date of this.GET_FILTER.dates) {
          const d = new Date(date)
          const ye = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(
            d,
          )
          const mo = new Intl.DateTimeFormat("ru", { month: "long" }).format(d)
          const da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)
          dates.push(`${da} ${mo} ${ye}`)
        }

        return dates.join(" - ")
      },
    },
    nextCalRangeText: {
      set() {},
      get() {
        const dates = []
        // eslint-disable-next-line no-restricted-syntax
        for (const date of this.GET_FILTER.next_cal_dates) {
          const d = new Date(date)
          const ye = new Intl.DateTimeFormat("ru", { year: "numeric" }).format(
            d,
          )
          const mo = new Intl.DateTimeFormat("ru", { month: "long" }).format(d)
          const da = new Intl.DateTimeFormat("ru", { day: "2-digit" }).format(d)
          dates.push(`${da} ${mo} ${ye}`)
        }

        return dates.join(" - ")
      },
    },
  },
}
</script>

<style scoped></style>
