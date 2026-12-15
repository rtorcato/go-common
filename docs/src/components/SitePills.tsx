import useDocusaurusContext from '@docusaurus/useDocusaurusContext'
import Pills from '@rtorcato/shared-docs/components/Pills'
import type { ReactElement } from 'react'

/**
 * The intro's meta-pill row. The version comes from `customFields` (the latest
 * git tag, read at build time in docusaurus.config.ts). go-common ships through
 * the Go module proxy, not npm, so the npm-only pills (downloads, Node range)
 * are left out.
 */
export default function SitePills(): ReactElement {
	const { siteConfig } = useDocusaurusContext()
	const { version } = siteConfig.customFields as { version: string }
	return <Pills version={version} license="MIT" format="Go ≥ 1.26" deps={0} />
}
