// Shared presentational primitives. Usable from Server and Client Components (no state).
import Link from 'next/link';
import type { ComponentProps, ReactNode } from 'react';
import type { FieldMetadata } from '@conform-to/react';
import { StickyHeader } from './StickyHeader';

// ---------- Icons (stroke SVG) ----------

const ICON_PATHS = {
  // Lucide (ISC) geometry, full precision; circles/rects written as path arcs so each icon is one `d`.
  home: 'M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
  users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M16 3.128a4 4 0 0 1 0 7.744M22 21v-2a4 4 0 0 0-3-3.87M5 7a4 4 0 1 0 8 0 4 4 0 1 0-8 0z',
  book: 'M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H19a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H6.5a1 1 0 0 1 0-5H20',
  megaphone:
    'M11 6a13 13 0 0 0 8.4-2.8A1 1 0 0 1 21 4v12a1 1 0 0 1-1.6.8A13 13 0 0 0 11 14H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2zM6 14a12 12 0 0 0 2.4 7.2 2 2 0 0 0 3.2-2.4A8 8 0 0 1 10 14M8 6v8',
  building:
    'M14 22v-4a2 2 0 1 0-4 0v4M18 10l3.447 1.724a1 1 0 0 1 .553.894V20a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2v-7.382a1 1 0 0 1 .553-.894L6 10M18 5v17M4 6l7.106-3.553a2 2 0 0 1 1.788 0L20 6M6 5v17M10 9a2 2 0 1 0 4 0 2 2 0 1 0-4 0z',
  user: 'M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2M8 7a4 4 0 1 0 8 0 4 4 0 1 0-8 0z',
  chevronLeft: 'm15 18-6-6 6-6',
  chevronRight: 'm9 18 6-6-6-6',
  chevronDown: 'm6 9 6 6 6-6',
  calendar: 'M8 2v4M16 2v4M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM3 10h18',
  plus: 'M5 12h14M12 5v14',
  cornerDownLeft: 'M20 4v7a4 4 0 0 1-4 4H4m5-5-5 5 5 5',
  search: 'm21 21-4.34-4.34M3 11a8 8 0 1 0 16 0 8 8 0 1 0-16 0z',
  phone:
    'M13.832 16.568a1 1 0 0 0 1.213-.303l.355-.465A2 2 0 0 1 17 15h3a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2A18 18 0 0 1 2 4a2 2 0 0 1 2-2h3a2 2 0 0 1 2 2v3a2 2 0 0 1-.8 1.6l-.468.351a1 1 0 0 0-.292 1.233 14 14 0 0 0 6.392 6.384',
  message: 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z',
  logOut: 'm16 17 5-5-5-5M21 12H9M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4',
  alert: 'm21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3M12 9v4M12 17h.01',
  inbox: 'M22 12h-6l-2 3h-4l-2-3H2M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z',
  graduationCap:
    'M21.42 10.922a1 1 0 0 0-.019-1.838L12.83 5.18a2 2 0 0 0-1.66 0L2.6 9.08a1 1 0 0 0 0 1.832l8.57 3.908a2 2 0 0 0 1.66 0zM22 10v6M6 12.5V16a6 3 0 0 0 12 0v-3.5',
  chart: 'M3 3v16a2 2 0 0 0 2 2h16M19 9l-5 5-4-4-3 3',
  layers:
    'M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83zM2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17',
  settings: 'M21 4h-7M10 4H3M21 12h-9M8 12H3M21 20h-5M12 20H3M14 2v4M8 10v4M16 18v4',
  sun: 'M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41',
  moon: 'M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z',
  monitor: 'M4 3h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2M8 21h8M12 17v4',
} as const;

export type IconName = keyof typeof ICON_PATHS;

export function Icon({ name, className = 'size-5' }: { name: IconName; className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" className={className} aria-hidden="true">
      <path d={ICON_PATHS[name]} />
    </svg>
  );
}

// ---------- Page header ----------

/** Sticky page title bar (design: Figma "Öğrenci Takip – PageHeader"). Styles live in globals.css `page-header`. */
export function PageHeader({ title, subtitle, backHref, trailing }: { title: string; subtitle?: ReactNode; backHref?: string; trailing?: ReactNode }) {
  return (
    <StickyHeader className="page-header">
      {backHref ? (
        <Link href={backHref} aria-label="Geri" className="page-header-back">
          <Icon name="chevronLeft" className="size-6" />
        </Link>
      ) : null}
      {/* Title and action wrap: a wide action drops under the title instead of squeezing it. */}
      <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-2">
        <div className="min-w-0 flex-[1_1_13rem]">
          <h1 className="line-clamp-2 text-2xl/[1.875rem] font-bold tracking-[-0.015em] text-balance text-ink md:line-clamp-none md:text-3xl/9">{title}</h1>
          {subtitle ? <div className="mt-0.5 text-sm/5 text-muted">{subtitle}</div> : null}
        </div>
        {trailing ? <div className="shrink-0">{trailing}</div> : null}
      </div>
    </StickyHeader>
  );
}

export function Section({ title, trailing }: { title: string; trailing?: ReactNode }) {
  return (
    <div className="mt-6 mb-2 flex min-h-8 items-center justify-between gap-2">
      <h2 className="text-lg/6 font-semibold text-ink">{title}</h2>
      {trailing}
    </div>
  );
}

// ---------- Card, badge, notice, list row ----------

export function Card({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <div className={`card ${className}`}>{children}</div>;
}

const TONES = {
  success: 'bg-present-soft text-present-ink',
  warning: 'bg-late-soft text-late-ink',
  danger: 'bg-absent-soft text-absent-ink',
  info: 'bg-primary-soft text-primary-ink',
  neutral: 'bg-divider text-ink-soft',
} as const;

export type Tone = keyof typeof TONES;

export function Badge({ children, tone = 'neutral' }: { children: ReactNode; tone?: Tone }) {
  return <span className={`inline-flex shrink-0 items-center rounded-full px-2.5 py-1 text-xs font-semibold ${TONES[tone]}`}>{children}</span>;
}

export function Notice({ children, tone = 'info' }: { children: ReactNode; tone?: Tone }) {
  return (
    <div className={`rounded-field px-3 py-2.5 text-sm ${TONES[tone]}`} role={tone === 'danger' ? 'alert' : 'status'} aria-live="polite">
      {children}
    </div>
  );
}

/** List row; with `href` the whole row is a link. Trailing actions stay outside the link. */
export function ListRow({ title, subtitle, href, trailing, leading }: { title: ReactNode; subtitle?: ReactNode; href?: string; trailing?: ReactNode; leading?: ReactNode }) {
  const body = (
    <>
      {leading}
      <div className="min-w-0 flex-1">
        <div className="truncate font-medium text-ink">{title}</div>
        {subtitle ? <div className="line-clamp-2 text-[13px] text-muted">{subtitle}</div> : null}
      </div>
    </>
  );
  if (!href) {
    return (
      <div className="list-row">
        {body}
        {trailing}
      </div>
    );
  }
  return (
    <div className="flex items-center border-b border-divider last:border-b-0">
      <Link href={href} className="flex min-h-14 min-w-0 flex-1 items-center gap-3 px-4 py-2 hover:bg-surface-muted">
        {body}
        {!trailing ? <Icon name="chevronRight" className="size-4 shrink-0 text-muted" /> : null}
      </Link>
      {trailing ? <div className="flex shrink-0 items-center gap-1 pr-3">{trailing}</div> : null}
    </div>
  );
}

export function EmptyState({ message, icon = 'inbox', action }: { message: string; icon?: IconName; action?: { label: string; href: string } }) {
  return (
    <div className="flex flex-col items-center gap-3 px-6 py-10 text-center">
      <Icon name={icon} className="size-10 text-line" />
      <p className="text-muted">{message}</p>
      {action ? (
        <Link href={action.href} className="btn-secondary">
          {action.label}
        </Link>
      ) : null}
    </div>
  );
}

// ---------- Form fields ----------
// Every field accepts either plain props (name, error, defaultValue) or a Conform `field` (see the form-handling skill).
// With `field`, name, id, default value and the first error come from Conform; explicit props still win.

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type ConformField = FieldMetadata<any, any, string[]>;

function fromField(field: ConformField | undefined) {
  if (!field) return {};
  const initial = field.initialValue;
  return {
    name: field.name,
    id: field.id,
    form: field.formId,
    error: field.errors?.[0],
    defaultValue: typeof initial === 'string' ? initial : undefined,
  };
}

export function FieldError({ id, children }: { id?: string; children?: ReactNode }) {
  if (!children) return null;
  return (
    <p id={id} className="mt-1.5 flex items-center gap-1 text-[13px] text-absent">
      <Icon name="alert" className="size-3.5" />
      {children}
    </p>
  );
}

type TextFieldProps = { label: string; name?: string; error?: string; hint?: string; field?: ConformField } & Omit<ComponentProps<'input'>, 'name'>;

export function TextField({ label, field, className = '', ...rest }: TextFieldProps) {
  const { name = '', error, hint, id, ...props } = { ...fromField(field), ...stripUndefined(rest) };
  const fieldId = id ?? `field-${name}`;
  return (
    <div className={className}>
      <label htmlFor={fieldId} className="field-label">
        {label}
      </label>
      <input
        key={field?.key}
        id={fieldId}
        name={name}
        className="field"
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${fieldId}-error` : undefined}
        {...props}
      />
      {error ? <FieldError id={`${fieldId}-error`}>{error}</FieldError> : hint ? <p className="mt-1.5 text-xs text-muted">{hint}</p> : null}
    </div>
  );
}

type TextAreaProps = { label: string; name?: string; error?: string; hint?: ReactNode; field?: ConformField } & Omit<ComponentProps<'textarea'>, 'name'>;

export function TextArea({ label, field, rows = 4, ...rest }: TextAreaProps) {
  const { name = '', error, hint, id, ...props } = { ...fromField(field), ...stripUndefined(rest) };
  const fieldId = id ?? `field-${name}`;
  return (
    <div>
      <label htmlFor={fieldId} className="field-label">
        {label}
      </label>
      <textarea
        key={field?.key}
        id={fieldId}
        name={name}
        rows={rows}
        className="field resize-y"
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${fieldId}-error` : undefined}
        {...props}
      />
      {error ? <FieldError id={`${fieldId}-error`}>{error}</FieldError> : hint ? <div className="mt-1.5 text-xs text-muted">{hint}</div> : null}
    </div>
  );
}

/** Chip-style choice (radio or checkbox). Works without JavaScript. */
export function ChipGroup({
  label,
  field,
  name = field?.name ?? '',
  options,
  selected = field?.initialValue as (string | number)[] | string | number | null | undefined,
  multiple,
  error = field?.errors?.[0],
}: {
  label: string;
  name?: string;
  options: { label: string; value: string | number }[];
  selected?: (string | number)[] | string | number | null;
  multiple?: boolean;
  error?: string;
  field?: ConformField;
}) {
  const errorId = field ? field.errorId : `field-${name}-error`;
  const isSelected = (v: string | number) => (Array.isArray(selected) ? selected.map(String).includes(String(v)) : String(selected) === String(v));
  return (
    <fieldset aria-invalid={error ? true : undefined} aria-describedby={error ? errorId : undefined}>
      <legend className="field-label">{label}</legend>
      <div className="flex flex-wrap gap-2">
        {options.map((o) => (
          <label key={`${field?.key ?? ''}-${o.value}`} className={`chip ${error ? 'border-absent' : ''}`}>
            <input
              type={multiple ? 'checkbox' : 'radio'}
              name={name}
              value={o.value}
              defaultChecked={isSelected(o.value)}
              form={field?.formId}
              className="sr-only"
            />
            {o.label}
          </label>
        ))}
      </div>
      <FieldError id={errorId}>{error}</FieldError>
    </fieldset>
  );
}

/**
 * On/off switch for a boolean field: a real checkbox (`role="switch"`) styled as a sliding toggle.
 * The whole row is the hit area. Works without JavaScript.
 */
export function SwitchField({ label, field }: { label: string; field: ConformField }) {
  return (
    <label className="flex min-h-12 cursor-pointer items-center justify-between gap-4 has-disabled:cursor-not-allowed">
      <span>{label}</span>
      <input
        key={field.key}
        type="checkbox"
        role="switch"
        name={field.name}
        form={field.formId}
        defaultChecked={!!field.initialValue}
        className="peer sr-only"
      />
      <span aria-hidden="true" className="switch-track" />
    </label>
  );
}

/** Drops undefined props so they do not override values taken from a Conform field. */
function stripUndefined<T extends object>(o: T): Partial<T> {
  return Object.fromEntries(Object.entries(o).filter(([, v]) => v !== undefined)) as Partial<T>;
}

/** Sticky save bar under a form (within thumb reach on phones). */
export function StickyActionBar({ children }: { children: ReactNode }) {
  return (
    // Phones: sticky above the tab bar, within thumb reach. Tablet/desktop: a plain right-aligned row after the form,
    // so it never floats over fields.
    <div className="sticky bottom-[calc(4rem+env(safe-area-inset-bottom))] z-10 -mx-4 mt-6 border-t border-line bg-surface/95 px-4 py-3 backdrop-blur md:static md:mx-0 md:flex md:justify-end md:border-0 md:bg-transparent md:p-0 md:backdrop-blur-none [&>*]:w-full md:[&>*]:w-auto md:[&>*]:min-w-56">
      {children}
    </div>
  );
}
