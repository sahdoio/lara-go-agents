import ProjectForm from '../../components/ProjectForm';
import AppLayout from '../../layouts/AppLayout';
import type { Project } from '../../types';

export default function Edit({ project }: { project: Project }) {
    return (
        <AppLayout title={`Edit ${project.name}`}>
            <ProjectForm action={`/projects/${project.id}`} method="put" project={project} submitLabel="Save changes" />
        </AppLayout>
    );
}
