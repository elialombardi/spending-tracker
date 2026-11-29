import { appTheme } from '../../../shared/ui/theme'

export const dashboardChartColors = [
    '#e07a5f',
    '#2a9d8f',
    appTheme.palette.warning.main,
    '#8fb86a',
    appTheme.palette.secondary.main,
    '#9b5f6b',
]

export const dashboardSpendingSeriesColors = [
    '#e07a5f',
    appTheme.palette.warning.main,
    appTheme.palette.secondary.main,
]

export const dashboardStatusColors = {
    neutral: appTheme.palette.secondary.main,
    positive: appTheme.palette.success.main,
    negative: appTheme.palette.error.main,
    highlight: appTheme.palette.warning.main,
}
