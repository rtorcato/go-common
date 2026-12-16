import Link from '@docusaurus/Link'
import useBaseUrl from '@docusaurus/useBaseUrl'
import useDocusaurusContext from '@docusaurus/useDocusaurusContext'
import CodeBlock from '@theme/CodeBlock'
import CommandBlock from '@rtorcato/shared-docs/components/CommandBlock'
import FeatureGrid, { FeatureCard } from '@rtorcato/shared-docs/components/FeatureGrid'
import Layout from '@theme/Layout'
import ThemedImage from '@theme/ThemedImage'
import clsx from 'clsx'
import { type KeyboardEvent, type ReactElement, useRef, useState } from 'react'
import styles from './index.module.css'

const TAGLINE = 'Go packages for building CLIs and services quicker.'

const EXAMPLES = [
	{
		pkg: 'env',
		code: `import "github.com/rtorcato/go-common/env"

// $ADDR, or ":8080" when it is unset
addr := env.String("ADDR", ":8080")

// $DEBUG, or false
debug := env.Bool("DEBUG", false)`,
	},
	{
		pkg: 'text',
		code: `import "github.com/rtorcato/go-common/text"

// "héllo w…"
text.Truncate("héllo wörld", 8)

// "hosts"
text.Plural(2, "host", "")`,
	},
	{
		pkg: 'file',
		code: `import "github.com/rtorcato/go-common/file"

// "/Users/you/.config/app.json"
path, err := file.ExpandHome("~/.config/app.json")

// all of the new file, or the old one untouched
err = file.WriteAtomic(path, data, 0o644)`,
	},
]

const PACKAGES = [
	{ name: 'env', desc: 'Typed environment variables with fallbacks.', fns: ['String', 'Bool'] },
	{
		name: 'text',
		desc: 'Rune-safe string helpers for terminal and log output.',
		fns: ['Truncate', 'Printable', 'Plural'],
	},
	{
		name: 'file',
		desc: 'Crash-safe writes, and ~ paths that resolve.',
		fns: ['WriteAtomic', 'WriteAtomicFunc', 'ExpandHome'],
	},
]

function CodeCard(): ReactElement {
	const [active, setActive] = useState(0)
	const tabs = useRef<(HTMLButtonElement | null)[]>([])
	// Arrow keys move between tabs (WAI-ARIA tabs pattern, automatic activation).
	function onKeyDown(e: KeyboardEvent) {
		const last = EXAMPLES.length - 1
		const next = {
			ArrowRight: active === last ? 0 : active + 1,
			ArrowLeft: active === 0 ? last : active - 1,
			Home: 0,
			End: last,
		}[e.key]
		if (next === undefined) return
		e.preventDefault()
		setActive(next)
		tabs.current[next]?.focus()
	}
	return (
		<div className={styles.codeCard}>
			<div
				className={styles.codeTabs}
				role="tablist"
				aria-label="Example package"
				onKeyDown={onKeyDown}
			>
				{EXAMPLES.map((ex, i) => (
					<button
						key={ex.pkg}
						ref={(el) => {
							tabs.current[i] = el
						}}
						type="button"
						role="tab"
						id={`hero-tab-${ex.pkg}`}
						aria-selected={i === active}
						aria-controls="hero-tabpanel"
						tabIndex={i === active ? 0 : -1}
						className={clsx(styles.codeTab, i === active && styles.codeTabActive)}
						onClick={() => setActive(i)}
					>
						{ex.pkg}
					</button>
				))}
			</div>
			<div
				id="hero-tabpanel"
				role="tabpanel"
				aria-labelledby={`hero-tab-${EXAMPLES[active].pkg}`}
				className={styles.codePanel}
			>
				<CodeBlock language="go">{EXAMPLES[active].code}</CodeBlock>
			</div>
		</div>
	)
}

function Hero(): ReactElement {
	const { version } = useDocusaurusContext().siteConfig.customFields as { version: string }
	const mark = { light: useBaseUrl('/img/logo.svg'), dark: useBaseUrl('/img/logo-dark.svg') }
	return (
		<header className={styles.hero}>
			<div className={styles.heroGlow} aria-hidden />
			<div className={styles.heroInner}>
				{/* Decorative: the wordmark below carries the name. */}
				<div className={styles.heroMarkWrap}>
					<ThemedImage className={styles.heroMark} alt="" sources={mark} />
				</div>
				<h1 className={styles.wordmark}>
					go<span className={styles.wmDash}>-</span>
					<span className={styles.wmCommon}>common</span>
				</h1>
				<p className={styles.tagline}>{TAGLINE}</p>
				<p className={styles.heroSub}>One package per concern. Standard library only.</p>
				<CodeCard />
				<div className={styles.heroButtons}>
					<Link className={clsx('button button--primary button--lg', styles.cta)} to="/docs">
						Get started →
					</Link>
					<Link className={clsx('button button--lg', styles.ctaSecondary)} to="/api">
						Browse the API
					</Link>
				</div>
				<div className={styles.install}>
					<CommandBlock commands={['go get github.com/rtorcato/go-common@latest']} />
				</div>
				<p className={styles.status}>
					v{version}, Go 1.26 or later. The API can change until 1.0:{' '}
					<Link to="https://github.com/rtorcato/go-common/blob/main/ROADMAP.md">
						see the roadmap
					</Link>
				</p>
			</div>
		</header>
	)
}

export default function Home(): ReactElement {
	return (
		<Layout title="go-common" description={TAGLINE}>
			<main>
				<Hero />
				<section className={styles.section} aria-label="Why go-common">
					<FeatureGrid>
						<FeatureCard icon="package" title="One package per concern">
							Import <code>go-common/env</code> on its own. There is no root package, so you pull in
							only what you use.
						</FeatureCard>
						<FeatureCard icon="layers" title="Standard library first">
							A third-party dependency needs a reason in the PR. Today there are none.
						</FeatureCard>
						<FeatureCard icon="shield" title="No init() side effects">
							No global state you cannot override, and nothing runs at import time.
						</FeatureCard>
						<FeatureCard icon="check" title="Runnable examples">
							Every package ships table tests and <code>Example</code> functions that run in CI.
						</FeatureCard>
					</FeatureGrid>
				</section>
				<section className={styles.section}>
					<div className={styles.sectionHead}>
						<h2 className={styles.h2}>Packages</h2>
						<Link className={styles.viewAll} to="/api">
							View full API →
						</Link>
					</div>
					<div className={styles.pkgGrid}>
						{PACKAGES.map((p) => (
							<Link key={p.name} to={`/api/${p.name}`} className={styles.card}>
								<h3 className={styles.cardName}>{p.name}</h3>
								<p className={styles.cardDesc}>{p.desc}</p>
								<div className={styles.chips}>
									{p.fns.map((f) => (
										<code key={f} className={styles.chip}>
											{f}
										</code>
									))}
								</div>
							</Link>
						))}
					</div>
				</section>
			</main>
		</Layout>
	)
}
