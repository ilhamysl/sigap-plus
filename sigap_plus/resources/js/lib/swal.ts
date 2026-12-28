import Swal, { type SweetAlertIcon } from 'sweetalert2';

const MAROON = '#800020';
const MAROON_DANGER = '#991B1B';
const SLATE_CANCEL = '#64748B';
const BONE_BG = '#FAF9F5';

export interface ConfirmOptions {
    title: string;
    text?: string;
    html?: string;
    confirmText?: string;
    cancelText?: string;
    danger?: boolean;
    icon?: SweetAlertIcon;
}

export async function swalConfirm(opts: ConfirmOptions): Promise<boolean> {
    const res = await Swal.fire({
        title: opts.title,
        text: opts.text,
        html: opts.html,
        icon: opts.icon ?? (opts.danger ? 'warning' : 'question'),
        background: BONE_BG,
        color: '#0F172A',
        showCancelButton: true,
        confirmButtonText: opts.confirmText ?? (opts.danger ? 'Ya, Lanjutkan' : 'Ya, Proses'),
        cancelButtonText: opts.cancelText ?? 'Batal',
        confirmButtonColor: opts.danger ? MAROON_DANGER : MAROON,
        cancelButtonColor: SLATE_CANCEL,
        reverseButtons: true,
        focusCancel: !!opts.danger,
    });
    return res.isConfirmed;
}

export function swalSuccess(title: string, text?: string) {
    return Swal.fire({
        title,
        text,
        icon: 'success',
        background: BONE_BG,
        color: '#0F172A',
        confirmButtonText: 'OK',
        confirmButtonColor: MAROON,
    });
}

export function swalError(title: string, text?: string) {
    return Swal.fire({
        title,
        text,
        icon: 'error',
        background: BONE_BG,
        color: '#0F172A',
        confirmButtonText: 'Tutup',
        confirmButtonColor: MAROON,
    });
}

export function swalWarning(title: string, text?: string) {
    return Swal.fire({
        title,
        text,
        icon: 'warning',
        background: BONE_BG,
        color: '#0F172A',
        confirmButtonText: 'Mengerti',
        confirmButtonColor: MAROON,
    });
}

export function swalInfo(title: string, text?: string) {
    return Swal.fire({
        title,
        text,
        icon: 'info',
        background: BONE_BG,
        color: '#0F172A',
        confirmButtonText: 'OK',
        confirmButtonColor: MAROON,
    });
}

export function swalToast(icon: SweetAlertIcon, title: string, text?: string) {
    return Swal.fire({
        toast: true,
        position: 'top-end',
        icon,
        title,
        text,
        background: BONE_BG,
        color: '#0F172A',
        showConfirmButton: false,
        timer: 3500,
        timerProgressBar: true,
    });
}

export function swalLoading(title: string, text?: string) {
    void Swal.fire({
        title,
        text: text ?? 'Mohon tunggu sebentar...',
        background: BONE_BG,
        color: '#0F172A',
        allowOutsideClick: false,
        allowEscapeKey: false,
        showConfirmButton: false,
        didOpen: () => {
            Swal.showLoading();
        },
    });
}

export function swalClose() {
    Swal.close();
}
