import { useSyncExternalStore } from 'react'
import { API_BASE, DEV_AUTH_PASSWORD, DEV_AUTH_USERNAME, isDevelopmentEnv } from '../../../shared/config'
import type { ApiError } from '../../../shared/api/types'
import type { AuthSession, UserCredentials } from '../types'
import { passkeyError, signInWithPasskey } from '../passkeys/browser'

const STORAGE_KEY = 'spending-tracker.auth-session'
const listeners = new Set<() => void>()
const MANUAL_LOGOUT_KEY = 'spending-tracker.manual-logout'

type AuthStatus = 'idle' | 'authenticating' | 'authenticated' | 'anonymous'
type AuthState = {
    message: string
    session: AuthSession | null
    status: AuthStatus
}

function createAuthError(message: string, code: ApiError['code'], status: number): ApiError {
    const error: ApiError = new Error(message)
    error.code = code
    error.status = status
    return error
}

export function isSessionExpired(session: AuthSession | null | undefined) {
    if (!session?.expires_at) {
        return true
    }

    return Date.parse(session.expires_at) <= Date.now()
}

function persistSession(session: AuthSession | null) {
    if (typeof window === 'undefined') {
        return
    }

    if (session) {
        window.sessionStorage.setItem(STORAGE_KEY, JSON.stringify(session))
        return
    }

    window.sessionStorage.removeItem(STORAGE_KEY)
}

function loadStoredSession(): AuthSession | null {
    if (typeof window === 'undefined') {
        return null
    }

    try {
        const raw = window.sessionStorage.getItem(STORAGE_KEY)
        if (!raw) {
            return null
        }

        const parsed = JSON.parse(raw)
        if (isSessionExpired(parsed)) {
            window.sessionStorage.removeItem(STORAGE_KEY)
            return null
        }

        return parsed
    } catch {
        window.sessionStorage.removeItem(STORAGE_KEY)
        return null
    }
}

let authState: AuthState = {
    message: '',
    session: loadStoredSession(),
    status: 'idle',
}

authState = {
    ...authState,
    status: authState.session ? 'authenticated' : 'anonymous',
}

function emitChange() {
    listeners.forEach((listener) => listener())
}

function setAuthState(nextState: AuthState) {
    authState = nextState
    emitChange()
}

function updateAuthState(partialState: Partial<AuthState>) {
    setAuthState({
        ...authState,
        ...partialState,
    })
}

export function getAuthState() {
    return authState
}

export function subscribeToAuth(listener: () => void) {
    listeners.add(listener)
    return () => {
        listeners.delete(listener)
    }
}

export function useAuthSession() {
    return useSyncExternalStore(subscribeToAuth, getAuthState, getAuthState)
}

export function canWrite(session: AuthSession | null | undefined) {
    return session?.role === 'Writer' || session?.role === 'Admin'
}

export function isAdmin(session: AuthSession | null | undefined) {
    return session?.role === 'Admin'
}

export function clearAuthMessage() {
    if (!authState.message) {
        return
    }

    updateAuthState({ message: '' })
}

function setAuthenticatedSession(session: AuthSession) {
    persistSession(session)
    try { if (typeof window !== 'undefined') window.sessionStorage.removeItem(MANUAL_LOGOUT_KEY) } catch (e) { console.error('Failed to remove manual logout flag', e) }
    setAuthState({
        message: '',
        session,
        status: 'authenticated',
    })
    return session
}

export function logout(message = '', manual = true) {
    if (typeof window !== 'undefined' && manual) {
        try { window.sessionStorage.setItem(MANUAL_LOGOUT_KEY, '1') } catch (e) { console.error('Failed to set manual logout flag', e) }
    }
    persistSession(null)
    setAuthState({
        message,
        session: null,
        status: 'anonymous',
    })
}

async function requestToken({ username, password, code }: UserCredentials & { code?: string }) {
    const response = await fetch(`${API_BASE}/api/auth/login`, {
        body: JSON.stringify({ username, password, code }),
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
        },
        method: 'POST',
    })

    if (response.status === 401 || response.status === 429) {
        const contentType = response.headers.get('content-type')
        const result: { code?: string; message?: string } | null = contentType?.includes('application/json')
            ? await response.json() : null
        if (result?.code === 'MFA_REQUIRED' || result?.code === 'MFA_INVALID' || result?.code === 'MFA_RATE_LIMITED') {
            throw createAuthError(result.message || 'Enter a valid authenticator or recovery code.', result.code, response.status)
        }
    }

    if (response.status === 401) {
        throw createAuthError('Invalid username or password.', 'AUTH_INVALID', 401)
    }

    if (!response.ok) {
        throw createAuthError(`Login failed with status ${response.status}.`, 'AUTH_LOGIN_FAILED', response.status)
    }

    return response.json()
}

export async function login(credentials: UserCredentials & { code?: string }) {
    updateAuthState({ message: '', status: 'authenticating' })

    try {
        const session = await requestToken(credentials)
        return setAuthenticatedSession(session)
    } catch (error) {
        updateAuthState({
            message: error instanceof Error ? error.message : 'Login failed.',
            session: null,
            status: 'anonymous',
        })
        throw error
    }

}

export async function loginWithPasskey() {
    updateAuthState({ message: '', status: 'authenticating' })
    try {
        setAuthenticatedSession(await signInWithPasskey())
    } catch (error) {
        updateAuthState({ message: passkeyError(error), session: null, status: 'anonymous' })
    }
}

let bootstrapPromise: Promise<AuthSession> | null = null

export async function bootstrapDevelopmentSession() {
    if (!isDevelopmentEnv) {
        return null
    }

    // respect manual logout flag: if user manually logged out, don't auto-bootstrap
    if (typeof window !== 'undefined') {
        try {
            if (window.sessionStorage.getItem(MANUAL_LOGOUT_KEY)) {
                console.warn('Manual logout flag is set, skipping development bootstrap')
                return null
            }
        } catch (e) { console.error('Failed to read manual logout flag', e) }
    }
    if (authState.session && !isSessionExpired(authState.session)) {
        return authState.session
    }

    if (bootstrapPromise) {
        return bootstrapPromise
    }

    updateAuthState({ message: '', status: 'authenticating' })

    bootstrapPromise = requestToken({
        password: DEV_AUTH_PASSWORD,
        username: DEV_AUTH_USERNAME,
    })
        .then((session) => setAuthenticatedSession(session))
        .catch((error) => {
            logout('Development login failed. Set VITE_AUTH_USERNAME and VITE_AUTH_PASSWORD or sign in manually.', false)
            throw error
        })
        .finally(() => {
            bootstrapPromise = null
        })

    return bootstrapPromise
}

export async function ensureAuthenticated(): Promise<AuthSession> {
    if (authState.session && !isSessionExpired(authState.session)) {
        return authState.session
    }

    if (authState.session) {
        console.warn('Session expired, logging out')
        logout('Your session expired. Please sign in again.', false)
    }

    if (isDevelopmentEnv) {
        return bootstrapDevelopmentSession()
    }

    throw createAuthError('Authentication is required.', 'AUTH_REQUIRED', 401)
}
