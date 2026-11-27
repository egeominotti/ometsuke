import type { components } from '@/api/generated/schema'

export type View = components['schemas']['EgressView']
export type Change = components['schemas']['EgressChange']
export const panel = 'flex min-w-0 flex-col gap-[12px] px-[20px] py-[16px]'
export const row = 'flex flex-wrap items-center gap-[12px]'
export const code = 'font-mono text-code-sm wrap-anywhere'
