import { useState, useEffect } from "react";
import { EmailBar } from "../components/EmailBar";
import { useVimKeys } from "../hooks/useVimKeys";
import { EmailView } from "./EmailView";


type Attachment = {
    Filename: string
    ContentType: string
    Size: number
}

type Address = {
    Name: string
    Mailbox: string
    Host: string
}

export type Email = {
    SeqNum: number
    Subject?: string
    From: Address[]
    To: Address[]
    Cc?: Address[]
    Date: Date
    Body?: string
    Attachments?: Attachment[]
}

const PORT = 8080

export const Home = () => {
    const [subject, setSubject] = useState("")
    const [emails, setEmails] = useState<Email[]>([])
    const [openedEmail, setOpenedEmail] = useState<Email | null>(null)
    const { mode, selectedIndex } = useVimKeys(
        emails.length,
        (index) => {
            console.log("opened", emails[index]);
            setOpenedEmail(emails[index])
        }
    )
    useEffect(() => {
        const baseURL = `http://localhost:${PORT}`
        const fetchMessage = async () => {
            const fetchURL = `${baseURL}/api/fetch-messages?start=1150`
            console.log(fetchURL)
            try {
                const response = await fetch(fetchURL)
                const data = (await response.json()).map((e: any) => ({
                    ...e,
                    date: new Date(e.date)
                })) as Email[]
                setEmails(data)
                console.log(data[0])
            } catch (err) {
                console.error("Error fetching emails: ", err)
            }
        }
        fetchMessage()
    }, [])
    return (
        <>
            {emails.map((email, index) => {
                return (
                    <EmailBar key={email.SeqNum} email={email} isSelected={index == selectedIndex} />
                )
            })}
            {openedEmail && <EmailView email={openedEmail} onClose={() => setOpenedEmail(null)} />}
        </>
    );
}

