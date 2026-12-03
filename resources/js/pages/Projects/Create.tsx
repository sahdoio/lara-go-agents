import ProjectForm from '../../components/ProjectForm';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New project">
            <ProjectForm action="/projects" method="post" submitLabel="Create project" />
        </AppLayout>
    );
}
