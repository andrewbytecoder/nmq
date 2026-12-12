import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles'

import { createVuetify } from 'vuetify'

export const vuetify = createVuetify({
  theme: {
    defaultTheme: 'light',
    themes: {
      light: {
        colors: {
          background: '#f5f7fb',
          surface: '#ffffff',
          primary: '#1f8aa8',
          secondary: '#16324f',
          success: '#36a56a',
          warning: '#e3a008',
        },
      },
      dark: {
        dark: true,
        colors: {
          background: '#111111',
          surface: '#202020',
          primary: '#4a9fd5',
          secondary: '#16324f',
          success: '#66bb6a',
          warning: '#ffa726',
          error: '#ef5350',
          info: '#4a9fd5',
        },
      },
    },
  },
})
