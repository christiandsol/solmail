import { useState, useEffect } from "react";


const PORT = 8080
export const EmailBar = () => {
    const [subject, setSubject] = useState("")
    useEffect(() => {
        const baseURL = `http://localhost:${PORT}`
        const fetchMessage = async () => {
            const fetchURL = `${baseURL}/api/fetch-messages?start=1150`
            console.log(fetchURL)
            const response = await fetch(fetchURL)
            const data = await response.text()
            console.log(data)
        }
        fetchMessage()
    }, [])
    return (
        <>
            {subject}
        </>
    );
}
