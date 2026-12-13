import Link from 'next/link';
import { Icon } from './ui';
import { pageHref, type PageInfo } from '@/lib/pagination';

type SearchParams = Record<string, string | string[] | undefined>;

/** 1 … 4 5 6 … 12: first, last and the neighbours of the current page; `null` marks a gap. */
function pageWindow(page: number, pageCount: number): (number | null)[] {
  const pages = new Set([1, pageCount, page - 1, page, page + 1].filter((p) => p >= 1 && p <= pageCount));
  const sorted = [...pages].sort((a, b) => a - b);
  return sorted.flatMap((p, i) => (i > 0 && p - sorted[i - 1] > 1 ? [null, p] : [p]));
}

/**
 * Page links under a list. Phones: previous / "2 / 5" / next. Tablet and desktop: page numbers too.
 * Renders nothing when everything fits on one page.
 */
export function Pagination({ pageInfo, path, searchParams, noun = 'kayıt' }: { pageInfo: PageInfo; path: string; searchParams: SearchParams; noun?: string }) {
  const { page, pageCount, total, offset, limit } = pageInfo;
  if (pageCount <= 1) return null;
  const href = (p: number) => pageHref(path, searchParams, p);
  const from = offset + 1;
  const to = Math.min(offset + limit, total);
  const step = 'inline-flex size-11 shrink-0 items-center justify-center rounded-field text-sm font-semibold';

  return (
    <nav aria-label="Sayfalar" className="mt-4 flex flex-col items-center gap-2 sm:flex-row sm:justify-between">
      <p className="text-sm text-muted tabular-nums" aria-live="polite">
        {total} {noun} içinden {from}–{to}
      </p>
      <div className="flex items-center gap-1">
        {page > 1 ? (
          <Link href={href(page - 1)} className={`${step} border border-line bg-surface text-ink hover:border-primary hover:bg-primary-soft hover:text-primary`} aria-label="Önceki sayfa">
            <Icon name="chevronLeft" />
          </Link>
        ) : (
          <span className={`${step} text-line`} aria-hidden="true">
            <Icon name="chevronLeft" />
          </span>
        )}

        <span className="px-3 text-sm font-semibold text-ink tabular-nums md:hidden">
          {page} / {pageCount}
        </span>
        <ol className="hidden items-center gap-1 md:flex">
          {pageWindow(page, pageCount).map((p, i) =>
            p === null ? (
              <li key={`gap-${i}`} className="w-6 text-center text-muted" aria-hidden="true">
                …
              </li>
            ) : (
              <li key={p}>
                {p === page ? (
                  <span aria-current="page" className={`${step} bg-primary text-on-accent tabular-nums`}>
                    {p}
                  </span>
                ) : (
                  <Link href={href(p)} className={`${step} text-ink tabular-nums hover:bg-primary-soft hover:text-primary`} aria-label={`Sayfa ${p}`}>
                    {p}
                  </Link>
                )}
              </li>
            ),
          )}
        </ol>

        {page < pageCount ? (
          <Link href={href(page + 1)} className={`${step} border border-line bg-surface text-ink hover:border-primary hover:bg-primary-soft hover:text-primary`} aria-label="Sonraki sayfa">
            <Icon name="chevronRight" />
          </Link>
        ) : (
          <span className={`${step} text-line`} aria-hidden="true">
            <Icon name="chevronRight" />
          </span>
        )}
      </div>
    </nav>
  );
}
