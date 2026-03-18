import { useState, useEffect } from "react";
import { Email } from "../pages/Home";
import './EmailBar.css'


const PORT = 8080

export const EmailBar = ({ email, isSelected }: { email: Email, isSelected: boolean }) => {
    return (
        <div className={`email-bar ${isSelected ? "selected" : ""}`}>
            <span className="email-sender">
                {email.From[0].Name || email.From[0].Mailbox}
            </span>
            <span className="email-content">
                <span className="email-subject">{email.Subject}</span>
                <span className="email-preview"> - {email.Body}</span>
            </span>
            <span className="email-time">
                {new Date(email.Date).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
            </span>
        </div>
    );
}
