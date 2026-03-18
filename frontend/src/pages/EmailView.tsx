import './EmailView.css'
import { Email } from '../pages/Home'

export const EmailView = ({ email, onClose }: { email: Email, onClose: () => void }) => {
    return (
        <div className="email-view">
            <div className="email-view-header">
                <span className="email-view-subject">{email.Subject}</span>
                <button className="email-view-close" onClick={onClose}>✕</button>
            </div>
            <div className="email-view-meta">
                <span>From: {email.From[0].Name || email.From[0].Mailbox}</span>
                <span>{new Date(email.Date).toLocaleString()}</span>
            </div>
            <div className="email-view-body">
                {email.Body}
            </div>
        </div>
    )
}
