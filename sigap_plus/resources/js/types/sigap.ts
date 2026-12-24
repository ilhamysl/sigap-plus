export type UserRole = 'super_admin' | 'admin' | 'operator';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    role: UserRole;
    is_active: boolean;
}

export interface SharedProps {
    name: string;
    status?: string | null;
    auth: {
        user: AuthUser | null;
    };
    sipesatPublicUrl: string;
    currentPath: string;
    [key: string]: unknown;
}

export interface FlashProps {
    toast?: string;
    toastError?: string;
    pairCode?: string;
    [key: string]: unknown;
}

export interface ProcessedLetter {
    id: number;
    srikandi_id: string;
    nomor_surat: string;
    perihal: string;
    pengirim: string;
    instansi: string;
    sifat: string;
    route: string;
    status: string;
    targets?: string | null;
    error_msg?: string | null;
    created_at: string;
}

export interface SipesatEmployee {
    id: number;
    name: string;
    aliases: string;
    wa_number: string;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface SipesatSetting {
    enabled: boolean;
    poll_interval_min: number;
    quiet_hours_enabled: boolean;
    quiet_start: string;
    quiet_end: string;
    group_jid: string;
    personal_phone: string;
    private_send_to_personal_enabled: boolean;
    private_send_to_employee_enabled: boolean;
    admin_phone: string;
    sensitive_keywords: string;
    send_pdf_attachment: boolean;
    kop_pesan: string;
    srikandi_status: string;
    srikandi_last_check_at?: string | null;
    srikandi_last_err?: string;
    baseline_done: boolean;
}

export interface SipesatState {
    setting?: SipesatSetting;
    wa?: {
        session?: {
            state?: string;
            phone?: string;
            name?: string;
            qr?: string;
            lastError?: string;
        };
    };
    wa_error?: string;
    bookmarklet?: string;
    snippet?: string;
}

export interface WAGroup {
    id: string;
    name: string;
    members: number;
    adminsOnly: boolean;
    isAdmin: boolean;
    canSend: boolean;
}

export interface AuditLogRow {
    id: number;
    user_id?: number | null;
    user_name: string;
    module: string;
    action: string;
    detail: string;
    ip_address: string;
    created_at: string;
}
