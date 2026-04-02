import type { ReactNode } from "react"

export const metadata = {
	title: "Blytz.site",
	description: "One-click EmDash deployment for SMEs and creators.",
}

export default function RootLayout({ children }: { children: ReactNode }) {
	return (
		<html lang="en">
			<body>{children}</body>
		</html>
	)
}
