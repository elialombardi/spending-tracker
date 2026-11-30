import { baseApi } from '../../../shared/api/baseApi'

export const mfaPath = '/api/auth/mfa'
type AuthenticatorStatus = { configured: boolean; enabled: boolean; recoveryCodesRemaining: number }

export const { useAuthenticatorStatusQuery } = baseApi.injectEndpoints({
    endpoints: build => ({
        authenticatorStatus: build.query<AuthenticatorStatus, void>({ query: () => '/auth/mfa' }),
    }),
})
