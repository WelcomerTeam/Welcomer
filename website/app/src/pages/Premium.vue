<template>
  <div class="relative min-h-screen">
    <Header />

    <main>
      <div id="overview" class="relative bg-secondary">
        <div class="absolute inset-0" aria-hidden="true">
          <div class="absolute inset-y-0 right-0 w-1/2 bg-primary" />
        </div>
        <div class="relative mx-auto max-w-7xl lg:px-6 lg:grid lg:grid-cols-2">
          <div class="px-6 pt-6 pb-12 bg-secondary lg:pt-12 lg:px-0 lg:pr-6">
            <div class="max-w-lg mx-auto lg:mx-0">
              <h1 class="text-base font-semibold tracking-wide text-primary">
                Welcomer Pro
              </h1>
              <h2 class="text-3xl font-bold text-left text-white flex justify-center tracking-tight">
                Everything you need to boost your server's engagement
              </h2>
              <div class="mt-12 space-y-8">
                <div v-for="feature in features" :key="feature.name" class="relative">
                  <dt>
                    <div class="absolute flex items-center justify-center w-12 h-12 rounded-md bg-secondary-light">
                      <font-awesome-icon :icon="feature.icon" class="w-6 h-6 text-white" aria-hidden="true" />
                    </div>
                    <p class="ml-16 text-xl font-semibold leading-6 text-white">
                      {{ feature.name }}
                      <span
                        class="inline-flex items-center px-3 py-0.5 rounded-full text-sm font-medium bg-secondary-light"
                        v-if="feature.soon">
                        Coming Soon
                      </span>
                    </p>
                  </dt>
                  <dd class="mt-1 ml-16 text-base text-gray-300">
                    {{ feature.description }}
                  </dd>
                </div>
              </div>
            </div>
          </div>
          <div class="px-4 py-12 bg-primary sm:px-6 lg:bg-none lg:px-0 lg:pl-8 lg:flex lg:items-center lg:justify-end">
            <div class="w-full lg:max-w-lg mx-auto space-y-8 lg:mx-0">
              <div>
                <span class="sr-only">Price</span>
                <p class="relative">
                  <span class="flex flex-col text-center" v-if="isDataFetched">
                    <span class="text-5xl font-bold text-white">from {{ formatCurrency(currency,
                                                                                       getFromPrice()) }}</span>
                    <span class="mt-2 text-base font-medium text-gray-100">per month</span>
                  </span>
                </p>
              </div>
              <ul class="grid gap-0.5 rounded sm:grid-cols-2">
                <li v-for="item in checklist" :key="item"
                    class="flex items-center px-4 py-4 space-x-3 text-base text-white bg-opacity-50">
                  <CheckIcon class="w-6 h-6 text-white" aria-hidden="true" />
                  <span>{{ item }}</span>
                </li>
              </ul>
              <a href="#plans"
                 class="flex items-center justify-center w-full px-8 py-4 text-lg font-medium leading-6 bg-white border border-transparent rounded-md text-primary hover:text-primary-dark hover:bg-gray-200 md:px-10">
                Get Welcomer Pro
              </a>
              <a href="#custom-backgrounds"
                 class="block text-base font-medium text-center text-white hover:text-gray-300">
                Get Custom Backgrounds Only
              </a>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white" id="plans">
        <div class="hero-preview">
          <div class="sm:flex sm:flex-col sm:align-center">
            <div class="prose-lg text-center">
              <!-- <div class="mb-16 bg-secondary-dark rounded-md p-2 text-white font-semibold prose-sm">Save 25% off a monthly and annual membership this black friday!</div> -->
              <h1 class="font-black leading-8 tracking-tight text-gray-900">
                Choose the plan you want
              </h1>
              <p class="text-lg text-gray-500 section-subtitle max-w-prose mx-auto">
                Get started with Welcomer Pro without any recurring payments.
              </p>
            </div>
            <div class="grid grid-cols-1 lg:grid-cols-6 gap-6 mt-8">
              <div class="flex gap-4 col-span-1 lg:col-span-5 w-full lg:w-fit">
                <div class="relative bg-gray-100 rounded-lg p-0.5 flex flex-wrap self-center shadow-sm">
                  <button type="button" @click="selectDuration(durationMonthly)" :class="[
                    durationSelected === durationMonthly
                      ? 'bg-white border-gray-300 text-gray-900 shadow-sm'
                      : 'border-transparent text-gray-700',
                    'relative border rounded-md py-2 w-full text-sm font-medium whitespace-nowrap focus:outline-none focus:ring-2 focus:ring-primary focus:z-10 lg:w-auto lg:px-8',
                  ]">
                    Monthly
                    <span v-if="isMonthlyRecurring"
                          class="inline-flex items-center ml-2 px-2.5 py-0.5 rounded-full text-xs font-bold bg-patreon text-white">
                      Recurring
                    </span>
                  </button>
                  <button type="button" @click="selectDuration(durationAnnually)" :class="[
                    'ml-0.5',
                    durationSelected === durationAnnually
                      ? 'bg-white border-gray-300 text-gray-900 shadow-sm'
                      : 'border-transparent text-gray-700',
                    'relative border rounded-md py-2 w-full text-sm font-medium whitespace-nowrap focus:outline-none focus:ring-2 focus:ring-primary focus:z-10 lg:w-auto lg:px-8',
                  ]">
                    Yearly
                    <span
                      class="inline-flex items-center ml-2 px-2.5 py-0.5 rounded-full text-xs font-bold bg-primary text-white">
                      20% off
                    </span>
                  </button>
                  <button type="button" @click="selectDuration(durationLifetime)" :class="[
                    'ml-0.5',
                    durationSelected === durationLifetime
                      ? 'bg-white border-gray-300 text-gray-900 shadow-sm'
                      : 'border-transparent text-gray-700',
                    'relative border rounded-md py-2 w-full text-sm font-medium whitespace-nowrap focus:outline-none focus:ring-2 focus:ring-primary focus:z-10 lg:w-auto lg:px-8',
                  ]">
                    Lifetime
                  </button>
                </div>
                <div class="relative bg-gray-100 rounded-lg p-0.5 flex flex-wrap self-center shadow-sm">
                  <a href="https://discord.com/discovery/applications/330416853971107840/store/1192217547316142130"
                     target="_blank">
                    <button type="button" :class="[
                      'ml-0.5',
                      'border-transparent text-white bg-[#5865f2]',
                      'relative border rounded-md py-2 w-full text-sm font-medium whitespace-nowrap focus:outline-none focus:ring-2 focus:ring-[#5865f2] focus:z-10 lg:w-auto lg:px-8',
                    ]">
                      <font-awesome-icon :icon="['fab', 'discord']" />
                      Discord
                    </button>
                  </a>
                </div>
              </div>
              <Menu as="div" class="relative inline-block col-span-1 text-right align-middle">
                <MenuButton
                  class="inline-flex w-fit justify-right gap-x-1.5 rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50">
                  {{ getCurrencySymbol(currency) + ' – ' + currency }}
                  <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-400" aria-hidden="true" />
                </MenuButton>

                <transition :show="open" enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95">
                  <MenuItems
                    class="absolute right-0 z-10 mt-2 w-24 origin-top-right rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                    <div class="py-1">
                      <MenuItem v-for="currencyOption in currencies" :key="currencyOption" as="template" v-slot="{ active }">
                        <div @click="selectCurrency(currencyOption)"
                             :class="[(active || currency === currencyOption) ? 'bg-gray-100 text-gray-900' : 'text-gray-700', 'block px-4 py-2 text-sm cursor-pointer']">
                          {{ getCurrencySymbol(currencyOption) + ' – ' + currencyOption }}
                        </div>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 mt-8">
              <div class="border-gray-300 border p-6 lg:p-12 rounded-lg shadow-sm bg-white text-gray-900 h-fit">
                <h3 class="text-2xl font-bold sm:text-3xl">
                  Welcomer Basic
                </h3>
                <p class="mt-4 text-sm leading-6 text-gray-600">Includes all the essentials for your discord server.</p>
                <p class="mt-6 flex items-baseline gap-x-1">
                  <span class="text-xl font-bold tracking-tight text-gray-900">Free</span>
                </p>

                <router-link :to="{ name: 'invite' }"><button type="button"
                                                              class="border-gray-300 hover:bg-gray-300 text-gray-900 border flex items-center justify-center px-5 py-3 mt-8 text-base font-medium rounded-md cursor-pointer w-full">Invite
                  Welcomer</button></router-link>
              </div>
              <div class="-order-1">
                <div class="border-primary bg-primary text-white border p-6 lg:p-12 rounded-lg shadow-sm h-fit">
                  <h3 class="text-2xl font-bold sm:text-3xl">
                    Welcomer Pro
                  </h3>
                  <p class="mt-4 text-sm leading-6">Unlock more Welcomer features. Aimed at emerging or
                    well-established communities.</p>
                  <p class="mt-4 flex items-baseline gap-x-1" v-if="isDataFetched">
                    <span class="text-xl font-bold tracking-tight">{{ formatCurrency(currency,
                                                                                     (getSKU(getRelativeSKU())?.costs[currency] /
                                                                                       Math.max(getSKU(getRelativeSKU())?.month_count, 1))) }}</span>
                    <span class="text-sm font-semibold leading-6">{{
                      getSKU(getRelativeSKU())?.month_count == -1 ? '' : (getSKU(getRelativeSKU())?.month_count > 1 ? '/ month*' : '/ month') }}</span>
                  </p>

                  <p v-if="(durationSelected == durationMonthly && isMonthlyRecurring && hasFreeTrial)"
                     class="text-sm font-medium leading-6"> 7 days free </p>
                  <p v-if="getSKU(getRelativeSKU())?.month_count > 1" class="text-sm font-medium leading-6">
                    Billed as {{ formatCurrency(currency,
                                                getSKU(getRelativeSKU())?.costs[currency]) }}
                  </p>


                  <button type="button" @click.prevent="selectSKU(getRelativeSKU())" :class="['bg-white hover:bg-gray-200', 'flex items-center justify-center px-5 py-3 mt-8 text-base font-medium text-primary border border-transparent rounded-md cursor-pointer w-full']">Get Started</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white" id="custom-backgrounds">
        <div class="hero-preview">
          <div class="prose-lg text-center">
            <h1 class="font-black leading-8 tracking-tight text-gray-900">
              Just want backgrounds?
            </h1>
          </div>
          <div class="pb-16 mt-8 bg-white sm:mt-12 sm:pb-20 lg:pb-28">
            <div class="relative">
              <div class="mx-auto border border-gray-300 rounded-lg shadow-sm lg:flex">
                <div class="flex-1 px-6 py-8 my-auto bg-white lg:p-12">
                  <h2 class="text-2xl font-bold text-gray-900 sm:text-3xl">
                    Custom Welcomer Backgrounds
                  </h2>
                  <p class="mt-6 text-base leading-7 text-gray-600">
                    Get unlimited custom Welcomer backgrounds on any
                    server you choose, no need for monthly commitments,
                    this plan lasts forever.
                  </p>
                </div>
                <div
                  class="px-6 py-8 text-center shadow-sm bg-secondary lg:flex-shrink-0 lg:flex lg:flex-col lg:justify-center lg:p-12">
                  <p class="text-lg font-medium leading-6 text-gray-100">
                    Pay once, own it forever
                  </p>
                  <div class="flex items-center justify-center mt-4 text-5xl font-bold text-white">
                    <span v-if="getSKU(skuCustomBackgrounds)">
                      {{ formatCurrency(currency, getSKU(skuCustomBackgrounds)?.costs[currency]) }}
                    </span>
                  </div>
                  <button type="button" @click.prevent="selectSKU(skuCustomBackgrounds)"
                          class="flex items-center justify-center px-5 py-3 mt-8 text-base font-medium text-white border border-transparent rounded-md cursor-pointer bg-secondary-light hover:bg-secondary-dark w-full">
                    Get Started
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-primary" id="faqs">
        <div class="hero-features">
          <div class="lg:grid lg:grid-cols-3 lg:gap-8">
            <div>
              <h1 class="text-3xl font-bold text-white">
                Frequently asked questions
              </h1>
              <p class="mt-4 text-lg text-white">
                Can't find what you are looking for? Reach out to us on our
                <a class="text-white hover:text-gray-300 underline" href="/support">support server</a>.
              </p>
            </div>
            <div class="mt-12 lg:mt-0 lg:col-span-2">
              <dl class="space-y-10 faq-container">
                <Disclosure as="div" v-for="faq in faqs" :key="faq.question" v-slot="{ open }">
                  <dt class="text-lg">
                    <DisclosureButton class="flex items-start justify-between w-full text-left">
                      <span :class="[open ? 'font-bold' : '', 'text-white']">
                        {{ faq.question }}
                      </span>
                      <span class="flex items-center h-6 ml-6">
                        <ChevronDownIcon :class="[
                          open ? '-rotate-180' : 'rotate-0',
                          'h-6 w-6 transform transition-all duration-100',
                        ]" aria-hidden="true" />
                      </span>
                    </DisclosureButton>
                  </dt>
                  <DisclosurePanel as="dd" class="pr-12 mt-2">
                    <span class="text-base text-gray-100" v-html="marked(faq.answer, true)"></span>
                  </DisclosurePanel>
                </Disclosure>
              </dl>
            </div>
          </div>
        </div>

        <TransitionRoot as="template" :show="showGuildSelector">
          <Dialog class="relative z-10" :open="showGuildSelector">
            <TransitionChild :show="showGuildSelector" as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
              <div class="fixed inset-0 bg-black/50 transition-opacity" />
            </TransitionChild>

            <div class="fixed inset-0 z-10 w-screen overflow-y-visible">
              <div class="flex min-h-full justify-center p-4 text-center items-center">
                <TransitionChild :show="showGuildSelector" as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
                  <DialogPanel class="bg-white text-secondary dark:bg-secondary dark:text-gray-50 relative transform overflow-y-visible rounded-md text-left shadow-xl transition-all my-8 w-full max-w-[512px]">
                    <div class="flex gap-4 align-top p-6 dark:bg-secondary-dark border-b dark:border-secondary-light bg-gray-100 border-gray-200 shadow-inner rounded-tl-md rounded-tr-md">
                      <div class="flex-1">Server Selection</div>
                      <button @click="showGuildSelector = false">
                        <font-awesome-icon icon="times" />
                      </button>
                    </div>

                    <div class="p-6">
                      <p>Choose a server for this subscription. You can only select servers that Welcomer is in.</p>

                      <div class="z-20">
                        <form-value :type="FormTypeGuildList" v-model="selectedGuildID" :inlineFormValue="true"></form-value>
                      </div>

                      <div class="mt-4">
                        <p class="mb-2 text-sm font-medium">Choose a payment method</p>
                        <div class="grid grid-cols-2 gap-2">
                          <button
                            type="button"
                            @click="selectedPaymentProvider = paymentProviderPaypal"
                            :aria-pressed="selectedPaymentProvider === paymentProviderPaypal"
                            :class="selectedPaymentProvider === paymentProviderPaypal ? 'border-primary bg-primary text-white' : 'border-gray-300'"
                            class="rounded-md border px-4 py-2 font-medium">
                            PayPal
                          </button>
                          <button
                            v-if="isStripeConfigured(selectedSKU)"
                            type="button"
                            @click="selectedPaymentProvider = paymentProviderStripe"
                            :disabled="!isStripeAvailable(selectedSKU)"
                            :aria-pressed="selectedPaymentProvider === paymentProviderStripe"
                            :class="[
                              selectedPaymentProvider === paymentProviderStripe ? 'border-primary bg-primary text-white' : 'border-gray-300',
                              !isStripeAvailable(selectedSKU) ? 'cursor-not-allowed opacity-50' : '',
                            ]"
                            class="rounded-md border px-4 py-2 font-medium">
                            Stripe
                          </button>
                        </div>
                        <p
                          v-if="isStripeConfigured(selectedSKU) && !isStripeAvailable(selectedSKU)"
                          class="mt-2 text-sm text-gray-500">
                          Stripe checkout supports {{ getSKU(selectedSKU)?.stripe_currencies?.join(', ') }}. Select a supported currency to use Stripe.
                        </p>
                      </div>

                      <div class="flex flex-col-reverse justify-start gap-2 sm:flex-row-reverse mt-4">
                        <button type="button" @click="createPayment()" :disabled="(!selectedGuildID && !isCreatePaymentInProgress) || isCreatePaymentInProgress || (selectedPaymentProvider === paymentProviderStripe && !isStripeAvailable(selectedSKU))" class="cta-button bg-primary hover:bg-primary-dark disabled:opacity-50">
                          <loading-icon class="mr-3" v-if="isCreatePaymentInProgress" />
                          Confirm
                        </button>
                        <button type="button" @click="selectedGuildID = null; createPayment()" :disabled="isCreatePaymentInProgress || (selectedPaymentProvider === paymentProviderStripe && !isStripeAvailable(selectedSKU))" class="focus:ring-primary focus:border-primary focus:outline-none border border-transparent font-semibold inline-flex items-center justify-center px-4 py-2 rounded-md shadow-sm text-sm text-black hover:bg-gray-200 dark:text-gray-50 dark:hover:bg-secondary-dark disabled:opacity-50">
                          Skip
                        </button>
                      </div>
                    </div>
                  </DialogPanel>
                </TransitionChild>
              </div>
            </div>
          </Dialog>
        </TransitionRoot>
      </div>
    </main>

    <Toast />

    <Footer />
  </div>
</template>

<style>
.faq-container a {
  text-decoration: underline;
}

.faq-container code {
  background: rgba(0, 0, 0, .2);
  padding: 2px;
}
</style>

<script>
import { ref } from "vue";

import {
  Dialog,
  DialogPanel,
  Disclosure,
  DisclosureButton,
  DisclosurePanel,
  Menu,
  MenuButton,
  MenuItem,
  MenuItems,
  RadioGroup,
  RadioGroupDescription,
  RadioGroupLabel,
  RadioGroupOption,
  TransitionChild,
  TransitionRoot,
} from "@headlessui/vue";
import { ChevronDownIcon } from "@heroicons/vue/outline";
import { CheckIcon } from "@heroicons/vue/solid";
import { useStore } from "vuex";

import billingAPI from "@/api/billing";
import FormValue from "@/components/dashboard/FormValue.vue";
import {
  FormTypeGuildList,
} from "@/components/dashboard/FormValueEnum";
import Toast from "@/components/dashboard/Toast.vue";
import Footer from "@/components/Footer.vue";
import Header from "@/components/Header.vue";
import LoadingIcon from "@/components/LoadingIcon.vue";
import { getErrorToast } from "@/utilities";



const features = [
  {
    name: "Animated Welcomer Backgrounds",
    icon: "photo-film",
    description:
      "Show off your awesome animated backgrounds to users who join, whatever it is. Except when it's rickroll...",
  },
  {
    name: "Time Roles",
    icon: "user-clock",
    soon: false,
    description:
      "Sometimes you don't want to give users a role immediately. Use timeroles to give them roles automatically when the time comes, it could be 10 minutes or in a year.",
  },
  {
    name: "Bot Customisation",
    icon: "plug-circle-bolt",
    description: "Customise your bot's username and avatar, and make it fit your server's theme.",
  },
];

const checklist = [
  "Custom Backgrounds",
  "Bot Customisation",
  "Flexible plans",
  "No recurring payments*",
];

const faqs = [
  {
    question: "I have donated, now what?",
    answer: "When you have donated through PayPal, Patreon or Discord, you should immediately receive your memberships. You can see these when doing `/membership list`, and will also autocomplete when doing `/membership add` on a server.",
  },
  {
    question: "I have donated through Patreon but I have not received my membership.",
    answer: "If you have not received your membership, you have to make sure your Discord account is linked to your Patreon account. You can do this by going to the [Patreon settings](https://www.patreon.com/settings/apps) and linking your Discord account. You can also link your Patreon account in the **Memberships** section on the dashboard.",
  },
  {
    question: "How can I automatically pay monthly for my membership with PayPal?",
    answer: "We now support monthly subscription plans. You can view the plans on [our premium page](/premium). We currently support monthly subscriptions, Patreon and Discord subscriptions. 6 month and 12 month plans do not automatically renew.",
  },
  {
    question: "How long do I keep custom backgrounds for?",
    answer: "Custom background memberships will last forever. There are a one-time payment, just make sure you do not remove your membership.",
  },
];

const durationMonthly = 1;
const durationAnnually = 3;
const durationLifetime = 4;

const skuCustomBackgrounds = "WEL/CBG";
const skuWelcomerPro = "WEL/1P1";
const skuWelcomerProAnnual = "WEL/1P12";
const skuWelcomerProLifetime = "WEL/1PLT";
const paymentProviderPaypal = "paypal";
const paymentProviderStripe = "stripe";

export default {
  components: {
    CheckIcon,
    ChevronDownIcon,
    Disclosure,
    DisclosureButton,
    DisclosurePanel,
    LoadingIcon,
    Footer,
    Header,
    Menu,
    MenuButton,
    MenuItem,
    MenuItems,
    RadioGroup,
    RadioGroupDescription,
    RadioGroupLabel,
    RadioGroupOption,
    Dialog,
    DialogPanel,
    TransitionChild,
    TransitionRoot,
    Toast,
    FormValue,
  },
  setup() {
    const store = useStore();
    store.dispatch("fetchGuilds");

    let durationSelected = ref(durationMonthly);
    let skus = ref([]);
    let currency = ref("USD");
    let currencies = ref([]);

    let isDataFetched = ref(false);
    let isDataError = ref(false);
    let isCreatePaymentInProgress = ref(false);
    let isMonthlyRecurring = ref(false);
    let hasFreeTrial = ref(false);

    let selectedGuildID = ref(null);
    let selectedSKU = ref(null);
    let selectedPaymentProvider = ref(paymentProviderStripe);
    let showGuildSelector = ref(false);

    return {
      FormTypeGuildList,

      features,
      checklist,
      faqs,

      currencies,
      currency,
      durationSelected,
      skus,

      isDataFetched,
      isDataError,

      isCreatePaymentInProgress,
      isMonthlyRecurring,
      hasFreeTrial,

      durationMonthly,
      durationAnnually,
      durationLifetime,

      skuCustomBackgrounds,
      skuWelcomerPro,
      skuWelcomerProAnnual,
      skuWelcomerProLifetime,

      selectedGuildID,
      selectedSKU,
      selectedPaymentProvider,
      showGuildSelector,
      paymentProviderPaypal,
      paymentProviderStripe,
    };
  },

  mounted() {
    var url = new URL(document.location);
    if (url.hash == "#success") {
      this.$store.dispatch("createToast", {
        title: "Your payment was successful, thank you for supporting us! 🎉 Check out the membership commands on your server to manage your memberships",
        icon: "heart",
        class: "text-white bg-primary",
        expiration: 60000,
      });
    } else if (url.hash == "#cancelled") {
      this.$store.dispatch("createToast", {
        title: "Checkout was cancelled. No payment was completed.",
        icon: "x",
        class: "text-white bg-secondary",
      });
    }

    this.fetchSKUs();
  },

  methods: {
    marked(text, embed) {
      return marked(text, embed, false, this.$store);
    },

    getLocale() {
      if (typeof navigator === "undefined") {
        return "en-US";
      }

      return (navigator.languages && navigator.languages.length) ? navigator.languages[0] : navigator.language;
    },

    formatCurrency(currency, value) {
      return new Intl.NumberFormat(this.getLocale(), {
        style: "currency",
        currency: currency,
      }).format(value);
    },

    getCurrencySymbol(currency) {
      return new Intl.NumberFormat(this.getLocale(), {
        style: 'currency',
        currency: currency
      }).formatToParts().filter((i) => i.type == 'currency')[0].value;
    },

    getFromPrice() {
      let minimumPrice = Number.MAX_SAFE_INTEGER;
      this.skus.forEach(sku => {
        minimumPrice = Math.min(minimumPrice, sku.costs[this.currency]);
      });

      return minimumPrice == Number.MAX_SAFE_INTEGER ? 0 : minimumPrice;
    },

    getRelativeSKU() {
      if (this.durationSelected == durationMonthly) {
        return this.skuWelcomerPro;
      } else if (this.durationSelected == durationAnnually) {
        return this.skuWelcomerProAnnual;
      } else if (this.durationSelected == durationLifetime) {
        return this.skuWelcomerProLifetime;
      } else {
        console.error(`Unknown sku for duration ${this.durationSelected}`)
      }
    },

    getSKU(skuName) {
      return this.skus.find((sku) => sku.id === skuName);
    },

    fetchSKUs() {
      this.isDataFetched = false;
      this.isDataError = false;

      billingAPI.getSKUs(
        (response) => {
          this.isDataFetched = true;
          this.skus = response.skus;
          this.currency = response.default_currency;
          this.currencies = response.available_currencies;

          this.skus.forEach((sku) => {
            if (sku.id === this.skuWelcomerPro) {
              this.isMonthlyRecurring = sku.is_recurring && sku.paypal_subscription_id !== "";
            }
          });
        },
        (error) => {
          this.$store.dispatch("createToast", getErrorToast(error));

          this.isDataFetched = true;
          this.isDataError = true;
        }
      )
    },

    selectCurrency(currency) {
      this.currency = currency;
      if (this.selectedPaymentProvider === paymentProviderStripe && !this.isStripeAvailableForCurrency()) {
        this.selectedPaymentProvider = paymentProviderPaypal;
      }
    },

    selectDuration(duration) {
      this.durationSelected = duration;
    },

    selectSKU(skuName) {
      this.showGuildSelector = true;
      this.selectedSKU = skuName;
    },

    isStripeAvailableForCurrency() {
      return this.skus.some((sku) => sku.stripe_currencies?.includes(this.currency) === true);
    },

    isStripeConfigured(skuName) {
      return (this.getSKU(skuName)?.stripe_currencies?.length ?? 0) > 0;
    },

    isStripeAvailable(skuName) {
      const sku = this.getSKU(skuName);
      return sku?.stripe_currencies?.includes(this.currency) === true;
    },

    createPayment() {
      const sku = this.getSKU(this.selectedSKU);

      this.isCreatePaymentInProgress = true;

      billingAPI.createPayment(sku.id, this.currency, this.selectedGuildID ? this.selectedGuildID.toString() : null, this.selectedPaymentProvider, (response) => {
        this.isCreatePaymentInProgress = false;
        window.location.href = response.url;
      }, (error) => {
        this.isCreatePaymentInProgress = false;
        this.$store.dispatch("createToast", getErrorToast(error));
      });
    }
  }
};
</script>
