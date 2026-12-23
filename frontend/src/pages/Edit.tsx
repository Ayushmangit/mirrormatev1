import { useState, type ReactNode } from "react";
import { ArrowLeft, X } from "lucide-react";
import { Link } from "react-router-dom";
import { Button, Input } from "../components/Ui";
import Nav from "./Nav";

const emptyProfile = {
    name: "",
    email: "",
    phone: "",
    location: "",
    headline: "",
    summary: "",
    college: "",
    degree: "",
    year: "",
    company: "",
    designation: "",
};

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="surface p-5 sm:p-6">
            <h2 className="mb-4 text-base font-semibold text-brand-navy">{title}</h2>
            {children}
        </section>
    );
}

export default function Edit() {
    const [profile, setProfile] = useState(emptyProfile);
    const [skills, setSkills] = useState<string[]>([]);
    const [newSkill, setNewSkill] = useState("");
    const [resume, setResume] = useState<File | null>(null);

    const update = (key: keyof typeof emptyProfile, value: string) => {
        setProfile((prev) => ({ ...prev, [key]: value }));
    };

    const addSkill = () => {
        const skill = newSkill.trim();

        if (skill && !skills.some((s) => s.toLowerCase() === skill.toLowerCase())) {
            setSkills((prev) => [...prev, skill]);
        }
        setNewSkill("");
    };

    const saveProfile = () => {
        console.log(profile);
        console.log(skills);
        console.log(resume);

        alert("Profile saved!");
    };

    return (
        <div className="app-shell">
            <Nav />

            <main className="mx-auto mt-7 mb-16 max-w-3xl px-4 sm:px-6">
                <Link className="back-link" to="/home">
                    <ArrowLeft size={16} /> Back to your space
                </Link>

                <header className="mb-5">
                    <h1 className="text-2xl font-bold text-brand-navy">Edit profile</h1>
                    <p className="mt-1 text-sm text-brand-muted">Keep your details up to date.</p>
                </header>

                <div className="flex flex-col gap-4">
                    <Section title="Personal details">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Input label="Full name" autoComplete="name" value={profile.name}
                                onChange={(e) => update("name", e.target.value)} />
                            <Input label="Email" type="email" autoComplete="email" value={profile.email}
                                onChange={(e) => update("email", e.target.value)} />
                            <Input label="Phone" type="tel" autoComplete="tel" value={profile.phone}
                                onChange={(e) => update("phone", e.target.value)} />
                            <Input label="Location" value={profile.location}
                                onChange={(e) => update("location", e.target.value)} />
                        </div>
                    </Section>

                    <Section title="Professional summary">
                        <div className="flex flex-col gap-4">
                            <Input label="Headline" value={profile.headline}
                                onChange={(e) => update("headline", e.target.value)} />
                            <label className="field">
                                <span className="field-label">About me</span>
                                <textarea
                                    className="w-full resize-y rounded-lg border border-brand-border bg-white p-3 text-[13px] text-brand-navy focus:border-brand-blue"
                                    value={profile.summary}
                                    onChange={(e) => update("summary", e.target.value)}
                                    rows={5}
                                />
                            </label>
                        </div>
                    </Section>

                    <Section title="Key skills">
                        <div className="flex items-end gap-2">
                            <Input
                                label="Add a skill"
                                className="min-w-0 flex-1"
                                value={newSkill}
                                onChange={(e) => setNewSkill(e.target.value)}
                                onKeyDown={(e) => {
                                    if (e.key === "Enter") {
                                        e.preventDefault();
                                        addSkill();
                                    }
                                }}
                                placeholder="Enter a skill"
                            />
                            <Button type="button" variant="secondary" className="h-[43px]" onClick={addSkill}>
                                Add skill
                            </Button>
                        </div>

                        {skills.length > 0 && (
                            <ul className="mt-4 flex flex-wrap gap-2">
                                {skills.map((skill) => (
                                    <li key={skill}
                                        className="inline-flex items-center gap-1.5 rounded-full bg-brand-blue/10 py-1 pr-2 pl-3 text-xs font-semibold text-brand-blue">
                                        {skill}
                                        <button
                                            type="button"
                                            aria-label={`Remove ${skill}`}
                                            className="cursor-pointer rounded-full p-0.5 hover:bg-brand-blue/15"
                                            onClick={() => setSkills((prev) => prev.filter((s) => s !== skill))}
                                        >
                                            <X size={13} />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Section>

                    <Section title="Education">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Input label="College" className="sm:col-span-2" value={profile.college}
                                onChange={(e) => update("college", e.target.value)} />
                            <Input label="Degree" value={profile.degree}
                                onChange={(e) => update("degree", e.target.value)} />
                            <Input label="Graduation year" inputMode="numeric" value={profile.year}
                                onChange={(e) => update("year", e.target.value)} />
                        </div>
                    </Section>

                    <Section title="Employment">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Input label="Company" value={profile.company}
                                onChange={(e) => update("company", e.target.value)} />
                            <Input label="Designation" value={profile.designation}
                                onChange={(e) => update("designation", e.target.value)} />
                        </div>
                    </Section>

                    <Section title="Resume">
                        <input
                            type="file"
                            aria-label="Upload resume"
                            accept=".pdf,.doc,.docx"
                            className="block w-full text-sm text-brand-muted file:mr-3 file:cursor-pointer file:rounded-lg file:border file:border-brand-border file:bg-white file:px-3 file:py-2 file:text-xs file:font-semibold file:text-brand-navy"
                            onChange={(e) => setResume(e.target.files?.[0] ?? null)}
                        />
                        {resume && <p className="mt-2 text-xs text-brand-muted">Selected: {resume.name}</p>}
                    </Section>

                    <div className="flex justify-end">
                        <Button type="button" onClick={saveProfile}>
                            Save changes
                        </Button>
                    </div>
                </div>
            </main>
        </div>
    );
}