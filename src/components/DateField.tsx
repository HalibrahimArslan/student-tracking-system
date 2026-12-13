'use client';

import { useEffect, useId, useRef, useState } from 'react';
import type { FieldMetadata } from '@conform-to/react';
import { DayPicker } from 'react-day-picker';
import { tr } from 'react-day-picker/locale';
import { FieldError, Icon } from './ui';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type ConformField = FieldMetadata<any, any, string[]>;

/** 'YYYY-MM-DD' → local Date (no time-zone shift). */
function parseIso(value: string | undefined): Date | undefined {
  const m = value ? /^(\d{4})-(\d{2})-(\d{2})$/.exec(value) : null;
  return m ? new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3])) : undefined;
}

function toIso(date: Date): string {
  const p = (n: number) => String(n).padStart(2, '0');
  return `${date.getFullYear()}-${p(date.getMonth() + 1)}-${p(date.getDate())}`;
}

const longDate = new Intl.DateTimeFormat('tr-TR', { day: 'numeric', month: 'long', year: 'numeric', weekday: 'long' });

/**
 * Date picker with a Turkish calendar popover. Submits `YYYY-MM-DD` under `name`, like a native date input.
 * Pass a Conform `field` (see the form-handling skill) or plain `name` / `defaultValue` / `error`.
 */
export function DateField({
  label,
  field,
  name = field?.name ?? '',
  defaultValue = typeof field?.initialValue === 'string' ? field.initialValue : undefined,
  error = field?.errors?.[0],
  min,
  max,
  hint,
  placeholder = 'Tarih seçin',
  className = '',
}: {
  label: string;
  field?: ConformField;
  name?: string;
  /** 'YYYY-MM-DD' */
  defaultValue?: string;
  error?: string;
  /** Earliest selectable day, 'YYYY-MM-DD'. */
  min?: string;
  /** Latest selectable day, 'YYYY-MM-DD'. */
  max?: string;
  hint?: string;
  placeholder?: string;
  className?: string;
}) {
  const [value, setValue] = useState(defaultValue ?? '');
  // A server reply can change the default (Conform remounts with a new key); follow it.
  const [seenDefault, setSeenDefault] = useState(defaultValue);
  if (seenDefault !== defaultValue) {
    setSeenDefault(defaultValue);
    setValue(defaultValue ?? '');
  }
  const inputRef = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const autoId = useId();
  const fieldId = field?.id ?? `field-${name || autoId}`;
  const errorId = field?.errorId ?? `${fieldId}-error`;
  const panelId = `${fieldId}-calendar`;

  const selected = parseIso(value);
  const minDate = parseIso(min);
  const maxDate = parseIso(max);
  const today = new Date();
  const todayAllowed = (!minDate || today >= minDate) && (!maxDate || toIso(today) <= toIso(maxDate));

  // Close on outside click and Escape; Escape returns focus to the trigger.
  useEffect(() => {
    if (!open) return;
    const onPointer = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    document.addEventListener('pointerdown', onPointer);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onPointer);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  /** Writes the value to the hidden input and fires the events Conform (and any form listener) validates on. */
  const choose = (date: Date | undefined) => {
    const next = date ? toIso(date) : '';
    setValue(next);
    const input = inputRef.current;
    if (input) {
      input.value = next;
      input.dispatchEvent(new Event('input', { bubbles: true }));
      input.dispatchEvent(new Event('change', { bubbles: true }));
    }
    setOpen(false);
    triggerRef.current?.focus();
  };

  return (
    <div ref={rootRef} className={`relative ${className}`}>
      <label htmlFor={fieldId} className="field-label">
        {label}
      </label>
      <button
        ref={triggerRef}
        id={fieldId}
        type="button"
        className={`field flex items-center gap-2.5 text-left ${error ? 'border-2 border-absent' : ''}`}
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-controls={open ? panelId : undefined}
        aria-describedby={error ? errorId : undefined}
        onClick={() => setOpen((o) => !o)}
      >
        <Icon name="calendar" className="size-5 shrink-0 text-primary" />
        <span className={`min-w-0 flex-1 truncate ${selected ? 'text-ink' : 'text-faint'}`}>{selected ? longDate.format(selected) : placeholder}</span>
        <Icon name="chevronDown" className={`size-4 shrink-0 text-muted transition-transform ${open ? 'rotate-180' : ''}`} />
      </button>
      {/* The submitted value. Conform listens to this input. */}
      <input ref={inputRef} name={name} value={value} onChange={() => {}} form={field?.formId} hidden />

      {open ? (
        <div
          id={panelId}
          role="dialog"
          aria-label={`${label} seçin`}
          className="absolute top-full left-0 z-30 mt-2 w-[min(21rem,calc(100vw-2rem))] rounded-card border border-line bg-surface p-3 shadow-[0_12px_32px_rgba(17,24,39,0.16)]"
        >
          <DayPicker
            mode="single"
            locale={tr}
            weekStartsOn={1}
            autoFocus
            selected={selected}
            defaultMonth={selected ?? (todayAllowed ? today : minDate ?? maxDate)}
            onSelect={choose}
            disabled={[...(minDate ? [{ before: minDate }] : []), ...(maxDate ? [{ after: maxDate }] : [])]}
            startMonth={minDate}
            endMonth={maxDate}
            classNames={{
              root: 'relative',
              months: 'relative',
              month: 'space-y-2',
              month_caption: 'flex h-10 items-center px-2',
              caption_label: 'text-base font-semibold text-ink first-letter:uppercase',
              nav: 'absolute top-0 right-0 flex h-10 items-center gap-1',
              button_previous: 'inline-flex size-9 items-center justify-center rounded-full text-ink hover:bg-surface-muted disabled:opacity-30',
              button_next: 'inline-flex size-9 items-center justify-center rounded-full text-ink hover:bg-surface-muted disabled:opacity-30',
              chevron: 'size-4 fill-current',
              month_grid: 'w-full border-collapse',
              weekdays: 'flex',
              weekday: 'flex-1 pb-1 text-center text-xs font-semibold text-muted',
              week: 'mt-1 flex',
              day: 'flex flex-1 justify-center p-0',
              day_button:
                'inline-flex size-10 items-center justify-center rounded-full text-sm text-ink tabular-nums hover:bg-primary-soft focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary',
              selected: '[&>button]:bg-primary [&>button]:font-semibold [&>button]:text-on-accent [&>button]:hover:bg-primary-dark',
              today: '[&>button]:font-bold [&>button]:text-primary [&>button]:ring-1 [&>button]:ring-primary/40',
              outside: '[&>button]:text-faint',
              disabled: '[&>button]:cursor-not-allowed [&>button]:opacity-30 [&>button]:hover:bg-transparent',
            }}
          />
          <div className="mt-2 flex items-center justify-between border-t border-divider pt-2">
            <button type="button" className="btn-text min-h-9 text-sm" onClick={() => choose(undefined)}>
              Temizle
            </button>
            {todayAllowed ? (
              <button type="button" className="btn-text min-h-9 text-sm" onClick={() => choose(today)}>
                Bugün
              </button>
            ) : null}
          </div>
        </div>
      ) : null}

      {error ? <FieldError id={errorId}>{error}</FieldError> : hint ? <p className="mt-1.5 text-xs text-muted">{hint}</p> : null}
    </div>
  );
}
