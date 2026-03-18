import { useEffect, useState } from "react"

export type Mode = "normal" | "insert"

export const useVimKeys = (
    listLength: number,
    onSelect: (index: number) => void
) => {
    const [mode, setMode] = useState<Mode>("normal")
    const [selectedIndex, setSelectedIndex] = useState(0)

    useEffect(() => {
        const handleKeyDown = (e: KeyboardEvent) => {
            if (mode === "normal") {
                switch (e.key) {
                    case "j":
                        e.preventDefault()
                        setSelectedIndex(i => Math.min(i + 1, listLength - 1))
                        console.log("DOWN")
                        console.log(selectedIndex)
                        break
                    case "k":
                        e.preventDefault()
                        setSelectedIndex(i => Math.max(i - 1, 0))
                        console.log("UP")
                        console.log(selectedIndex)
                        break
                    case "Enter":
                        onSelect(selectedIndex)
                        console.log("SELECT")
                        break
                    case "i":
                        setMode("insert")
                        console.log("INSERT")
                        break
                }
            } else {
                if (e.key === "Escape") {
                    console.log("NORMALMODE")
                    setMode("normal")
                }
            }
        }

        window.addEventListener("keydown", handleKeyDown)
        return () => window.removeEventListener("keydown", handleKeyDown)
    }, [mode, selectedIndex, listLength])

    return { mode, selectedIndex }
}
