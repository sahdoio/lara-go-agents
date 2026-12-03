import { Link, router } from '@inertiajs/react';

import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { Paginated, Project } from '../../types';

interface Props {
    projects: Paginated<Project>;
}

export default function Index({ projects }: Props) {
    function destroy(project: Project) {
        const tasks = project.tasks_count ?? 0;
        const warning = tasks > 0 ? ` Its ${tasks} task${tasks === 1 ? '' : 's'} will be deleted too.` : '';

        if (confirm(`Delete ${project.name}?${warning}`)) {
            router.delete(`/projects/${project.id}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout
            title="Projects"
            actions={
                <Link
                    href="/projects/create"
                    className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700"
                >
                    New project
                </Link>
            }
        >
            <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-zinc-50 text-zinc-500">
                        <tr>
                            <th className="px-5 py-3 font-medium">Name</th>
                            <th className="px-5 py-3 font-medium">Description</th>
                            <th className="px-5 py-3 font-medium">Tasks</th>
                            <th className="px-5 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                        {projects.data.map((project) => (
                            <tr key={project.id}>
                                <td className="px-5 py-3 font-medium">{project.name}</td>
                                <td className="px-5 py-3 text-zinc-600">{project.description ?? '—'}</td>
                                <td className="px-5 py-3">
                                    <Link
                                        href={`/tasks?project_id=${project.id}`}
                                        className="text-zinc-600 underline-offset-2 hover:text-zinc-900 hover:underline"
                                    >
                                        {project.tasks_count ?? 0}
                                    </Link>
                                </td>
                                <td className="px-5 py-3">
                                    <div className="flex justify-end gap-3">
                                        <Link
                                            href={`/projects/${project.id}/edit`}
                                            className="text-zinc-600 hover:text-zinc-900"
                                        >
                                            Edit
                                        </Link>
                                        <button
                                            type="button"
                                            onClick={() => destroy(project)}
                                            className="text-red-600 hover:text-red-800"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="flex items-center justify-between">
                <span className="text-sm text-zinc-500">
                    {projects.total > 0
                        ? `Showing ${projects.from}–${projects.to} of ${projects.total}`
                        : 'No projects yet'}
                </span>
                <Pagination links={projects.links} />
            </div>
        </AppLayout>
    );
}
