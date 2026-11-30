import { useEffect, useState } from 'react'
import { API_BASE } from '../../../shared/config'
import type { AuthSession } from '../types'

export const passkeyPath = '/api/auth/passkeys'
export type Ceremony<T> = { id: string; options: T }

type Configuration = { enabled: boolean; origin?: string }
type Availability = 'checking' | 'ready' | 'unsupported' | 'disabled' | 'wrong-origin' | 'error'

async function publicRequest<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetch(`${API_BASE}${passkeyPath}${path}`, init)
    if (!response.ok) {
        const type = response.headers.get('content-type')
        const data: { message?: string } | null = type?.includes('application/json') ? await response.json() : null
        throw new Error(data?.message || `Passkey request failed (${response.status}).`)
    }
    return response.json()
}

export function usePasskeyAvailability(): Availability {
    const [availability, setAvailability] = useState<Availability>('checking')
    useEffect(() => {
        const controller = new AbortController()
        async function check() {
            try {
                const config = await publicRequest<Configuration>('/configuration', { signal: controller.signal })
                if (!controller.signal.aborted) {
                    if (!config.enabled) setAvailability('disabled')
                    else if (!config.origin || new URL(config.origin).origin !== location.origin) setAvailability('wrong-origin')
                    else if (!globalThis.isSecureContext ||
                        typeof globalThis.PublicKeyCredential?.parseCreationOptionsFromJSON !== 'function' ||
                        typeof globalThis.PublicKeyCredential?.parseRequestOptionsFromJSON !== 'function' ||
                        typeof globalThis.PublicKeyCredential?.prototype.toJSON !== 'function') setAvailability('unsupported')
                    else setAvailability('ready')
                }
            } catch {
                if (!controller.signal.aborted) setAvailability('error')
            }
        }
        void check()
        return () => controller.abort()
    }, [])
    return availability
}

export function passkeyError(error: unknown): string {
    if (error instanceof DOMException && error.name === 'NotAllowedError') {
        return 'The passkey request was cancelled, timed out, or no matching passkey was found.'
    }
    return error instanceof Error ? error.message : 'Unable to complete the passkey request.'
}

export async function signInWithPasskey(): Promise<AuthSession> {
    const pending = await publicRequest<Ceremony<PublicKeyCredentialRequestOptionsJSON>>('/login/options', { method: 'POST' })
    const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(pending.options)
    const credential = await navigator.credentials.get({ publicKey })
    if (!(credential instanceof PublicKeyCredential)) throw new Error('No passkey was selected.')
    return publicRequest<AuthSession>('/login/verify', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: pending.id, credential: credential.toJSON() }),
    })
}
