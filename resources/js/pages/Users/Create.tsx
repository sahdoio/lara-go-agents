import UserForm from '../../components/UserForm';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New user">
            <UserForm action="/users" method="post" submitLabel="Create user" />
        </AppLayout>
    );
}
