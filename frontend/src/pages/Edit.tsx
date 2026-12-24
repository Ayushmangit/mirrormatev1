import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ChangeEvent,
  type FormEvent,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import { X } from "lucide-react";
import { useAppDispatch, useAppSelector } from "../store/hooks";
import {
  addEducation,
  addEmployment,
  deleteEmployment,
  getCareerPreferences,
  getEducation,
  getEmployments,
  getSkills,
  searchCompanies,
  updateCareerPreferences,
  updateEmployment,
  updateSkills,
} from "../store/profileThunks";

interface SkillRecord {
  skills: string[];
  language: string[];
}

interface EducationRecord {
  id: number;
  institution: string;
  degree: string;
  field_of_study: string;
  start_date: string;
  end_date?: string | null;
}

interface CompanyRecord {
  id: number;
  name: string;
  industry?: string;
  website?: string;
}

interface EmploymentRecord {
  id: number;
  company_id: number;
  job_title: string;
  employment_type: string;
  location?: string;
  start_date: string;
  end_date?: string | null;
  description?: string;
  company: CompanyRecord;
}

interface CareerPreferenceRecord {
  looking_for: string[];
  availability_to_work: string;
  preferred_location: string[];
}

type SectionKey = "skills" | "education" | "employment" | "career";
type EmploymentType =
  | "full_time"
  | "part_time"
  | "self_employed"
  | "freelance"
  | "internship"
  | "contract"
  | "apprenticeship";

const inputClass =
  "w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm text-slate-900 outline-none focus:border-blue-600 focus:ring-1 focus:ring-blue-600 disabled:cursor-not-allowed disabled:bg-slate-100";
const BUTTON_TYPE = "button" as const;
const SUBMIT_TYPE = "submit" as const;

const emptyEducation = {
  institution: "",
  degree: "",
  fieldOfStudy: "",
  startDate: "",
  endDate: "",
};

const emptyEmployment = {
  jobTitle: "",
  employmentType: "full_time" as EmploymentType,
  location: "",
  startDate: "",
  endDate: "",
  description: "",
};

function Section({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <h2 className="mb-4 text-base font-semibold text-slate-900">{title}</h2>
      {children}
    </section>
  );
}

function EditableTagList({
  title,
  values,
  value,
  disabled,
  onValueChange,
  onAdd,
  onRemove,
}: {
  title: string;
  values: string[];
  value: string;
  disabled: boolean;
  onValueChange: (value: string) => void;
  onAdd: () => void;
  onRemove: (value: string) => void;
}) {
  return (
    <div>
      <div className="flex items-end gap-2">
        <label className="flex min-w-0 flex-1 flex-col gap-2 text-sm font-medium">
          Add {title.toLowerCase()}
          <input
            className={inputClass}
            maxLength={100}
            placeholder={`Enter ${title.toLowerCase().slice(0, -1)}`}
            value={value}
            disabled={disabled}
            onChange={(event: ChangeEvent<HTMLInputElement>) =>
              onValueChange(event.target.value)
            }
            onKeyDown={(event: KeyboardEvent<HTMLInputElement>) => {
              if (event.key === "Enter") {
                event.preventDefault();
                onAdd();
              }
            }}
          />
        </label>
        <button
          type={BUTTON_TYPE}
          onClick={onAdd}
          disabled={disabled || !value.trim()}
          className="shrink-0 rounded-lg border border-blue-600 px-4 py-2.5 text-sm font-semibold text-blue-600 hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-50"
        >
          Add
        </button>
      </div>
      {values.length > 0 && (
        <ul className="mt-4 flex flex-wrap gap-2">
          {values.map((item) => (
            <li
              key={item}
              className="inline-flex items-center gap-2 rounded-full bg-blue-50 px-3 py-1.5 text-sm font-medium text-blue-700"
            >
              {item}
              <button
                type={BUTTON_TYPE}
                aria-label={`Remove ${item}`}
                disabled={disabled}
                className="rounded-full p-1 hover:bg-blue-100 disabled:opacity-50"
                onClick={() => onRemove(item)}
              >
                <X size={14} />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function getResponseValue<T>(response: unknown, key: string): T {
  if (!response || typeof response !== "object") {
    throw new Error("The server returned an unexpected response.");
  }
  const value = (response as Record<string, unknown>)[key];
  if (value === undefined || value === null) {
    throw new Error("The server returned an unexpected response.");
  }
  return value as T;
}

function getResponseArray<T>(response: unknown, key: string): T[] {
  const value = getResponseValue<unknown>(response, key);
  if (!Array.isArray(value)) {
    throw new Error("The server returned an unexpected response.");
  }
  return value as T[];
}

function errorMessage(error: unknown): string {
  if (typeof error === "string") return error;
  if (error instanceof Error) return error.message;
  return "Something went wrong. Please try again.";
}

function isNotFound(error: unknown): boolean {
  return typeof error === "string" && /not found/i.test(error);
}

function uniqueValue(value: string, values: string[]): string[] {
  const cleanValue = value.trim();
  if (
    !cleanValue ||
    values.length >= 100 ||
    values.some((item) => item.toLowerCase() === cleanValue.toLowerCase())
  ) {
    return values;
  }
  return [...values, cleanValue];
}

export default function Edit() {
  const dispatch = useAppDispatch();
  const user = useAppSelector((state) => state.auth.user);
  const profile = useAppSelector((state) => state.profile);
  const handle = user?.handle ?? "";

  const [skills, setSkills] = useState<string[]>([]);
  const [languages, setLanguages] = useState<string[]>([]);
  const [newSkill, setNewSkill] = useState("");
  const [newLanguage, setNewLanguage] = useState("");
  const [skillsReady, setSkillsReady] = useState(false);
  const [skillsDirty, setSkillsDirty] = useState(false);

  const [educationForm, setEducationForm] = useState(emptyEducation);
  const [educationReady, setEducationReady] = useState(false);
  const [addingEducation, setAddingEducation] = useState(false);

  const [employmentForm, setEmploymentForm] = useState(emptyEmployment);
  const [employmentReady, setEmploymentReady] = useState(false);
  const [selectedCompany, setSelectedCompany] = useState<CompanyRecord | null>(
    null,
  );
  const [companyQuery, setCompanyQuery] = useState("");
  const [companyResults, setCompanyResults] = useState<CompanyRecord[]>([]);
  const [companySearchLoading, setCompanySearchLoading] = useState(false);
  const [companySearchError, setCompanySearchError] = useState<string | null>(
    null,
  );
  const [editingEmploymentId, setEditingEmploymentId] = useState<number | null>(
    null,
  );
  const [employmentBusy, setEmploymentBusy] = useState(false);

  const [careerForm, setCareerForm] = useState<CareerPreferenceRecord>({
    looking_for: [],
    availability_to_work: "",
    preferred_location: [],
  });
  const [newLocation, setNewLocation] = useState("");
  const [careerReady, setCareerReady] = useState(false);
  const [careerDirty, setCareerDirty] = useState(false);

  const [loadErrors, setLoadErrors] = useState<
    Partial<Record<SectionKey, string>>
  >({});
  const [feedback, setFeedback] = useState<{
    kind: "success" | "error";
    message: string;
  } | null>(null);
  const [savingProfile, setSavingProfile] = useState(false);

  const initialLoadStarted = useRef(false);
  const profileSaveLock = useRef(false);
  const educationSaveLock = useRef(false);
  const employmentSaveLock = useRef(false);

  const educationResponse = profile.education as
    | { educations?: EducationRecord[] }
    | null;
  const educationRecords = Array.isArray(educationResponse?.educations)
    ? educationResponse.educations
    : [];
  const employmentResponse = profile.employments as
    | { employments?: EmploymentRecord[] }
    | null;
  const employmentRecords = Array.isArray(employmentResponse?.employments)
    ? employmentResponse.employments
    : [];

  const clearLoadError = (section: SectionKey) => {
    setLoadErrors((current) => ({ ...current, [section]: undefined }));
  };

  const setLoadError = (section: SectionKey, message: string) => {
    setLoadErrors((current) => ({ ...current, [section]: message }));
  };

  const loadSkills = useCallback(async (): Promise<boolean> => {
    clearLoadError("skills");
    try {
      const response = await dispatch(getSkills()).unwrap();
      const record = getResponseValue<SkillRecord>(response, "skill");
      if (!Array.isArray(record.skills) || !Array.isArray(record.language)) {
        throw new Error("The server returned an unexpected skills response.");
      }
      setSkills(record.skills);
      setLanguages(record.language);
      setSkillsReady(true);
      return true;
    } catch (error) {
      if (isNotFound(error)) {
        setSkills([]);
        setLanguages([]);
        setSkillsReady(true);
        return true;
      }
      setLoadError("skills", errorMessage(error));
      return false;
    }
  }, [dispatch]);

  const loadEducation = useCallback(async (): Promise<boolean> => {
    clearLoadError("education");
    try {
      const response = await dispatch(getEducation()).unwrap();
      getResponseArray<EducationRecord>(response, "educations");
      setEducationReady(true);
      return true;
    } catch (error) {
      setLoadError("education", errorMessage(error));
      return false;
    }
  }, [dispatch]);

  const loadEmployments = useCallback(async (): Promise<boolean> => {
    if (!handle) {
      setLoadError("employment", "Your account handle is not available.");
      return false;
    }
    clearLoadError("employment");
    try {
      const response = await dispatch(getEmployments(handle)).unwrap();
      getResponseArray<EmploymentRecord>(response, "employments");
      setEmploymentReady(true);
      return true;
    } catch (error) {
      setLoadError("employment", errorMessage(error));
      return false;
    }
  }, [dispatch, handle]);

  const loadCareerPreferences = useCallback(async (): Promise<boolean> => {
    clearLoadError("career");
    try {
      const response = await dispatch(getCareerPreferences()).unwrap();
      const record =
        getResponseValue<CareerPreferenceRecord>(response, "career_preference");
      if (
        !Array.isArray(record.looking_for) ||
        !Array.isArray(record.preferred_location) ||
        typeof record.availability_to_work !== "string"
      ) {
        throw new Error(
          "The server returned an unexpected career preferences response.",
        );
      }
      setCareerForm(record);
      setCareerReady(true);
      return true;
    } catch (error) {
      if (isNotFound(error)) {
        setCareerForm({
          looking_for: [],
          availability_to_work: "",
          preferred_location: [],
        });
        setCareerReady(true);
        return true;
      }
      setLoadError("career", errorMessage(error));
      return false;
    }
  }, [dispatch]);

  useEffect(() => {
    if (!handle || initialLoadStarted.current) return;
    initialLoadStarted.current = true;
    void loadSkills();
    void loadEducation();
    void loadEmployments();
    void loadCareerPreferences();
  }, [handle, loadCareerPreferences, loadEducation, loadEmployments, loadSkills]);

  useEffect(() => {
    const query = companyQuery.trim();
    if (!query) {
      setCompanyResults([]);
      setCompanySearchError(null);
      setCompanySearchLoading(false);
      return;
    }

    let active = true;
    const timer = window.setTimeout(async () => {
      setCompanySearchLoading(true);
      setCompanySearchError(null);
      const result = await dispatch(searchCompanies(query));
      if (!active) return;
      setCompanySearchLoading(false);
      if (searchCompanies.fulfilled.match(result)) {
        try {
          setCompanyResults(
            getResponseArray<CompanyRecord>(result.payload, "companies"),
          );
        } catch (error) {
          setCompanySearchError(errorMessage(error));
        }
      } else {
        setCompanySearchError(
          typeof result.payload === "string"
            ? result.payload
            : "Company search failed. Please try again.",
        );
      }
    }, 250);

    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [companyQuery, dispatch]);

  const addSkill = () => {
    const next = uniqueValue(newSkill, skills);
    if (next !== skills) {
      setSkills(next);
      setSkillsDirty(true);
      setNewSkill("");
    }
  };

  const addLanguage = () => {
    const next = uniqueValue(newLanguage, languages);
    if (next !== languages) {
      setLanguages(next);
      setSkillsDirty(true);
      setNewLanguage("");
    }
  };

  const toggleLookingFor = (value: "jobs" | "internships") => {
    setCareerForm((current) => ({
      ...current,
      looking_for: current.looking_for.includes(value)
        ? current.looking_for.filter((item) => item !== value)
        : [...current.looking_for, value],
    }));
    setCareerDirty(true);
  };

  const saveProfileChanges = async () => {
    if (profileSaveLock.current || savingProfile) return;
    if (
      (!skillsDirty && !careerDirty) ||
      (skillsDirty && !skillsReady) ||
      (careerDirty && !careerReady)
    ) {
      return;
    }
    if (
      careerDirty &&
      (careerForm.looking_for.length === 0 ||
        !careerForm.availability_to_work ||
        careerForm.preferred_location.length === 0)
    ) {
      setFeedback({
        kind: "error",
        message:
          "Choose at least one opportunity type, availability, and location.",
      });
      return;
    }

    profileSaveLock.current = true;
    setSavingProfile(true);
    setFeedback(null);
    try {
      if (skillsDirty) {
        await dispatch(updateSkills({ skills, language: languages })).unwrap();
        if (!(await loadSkills())) {
          throw new Error("Skills were saved, but could not be refreshed.");
        }
        setSkillsDirty(false);
      }

      if (careerDirty) {
        await dispatch(
          updateCareerPreferences({
            looking_for: careerForm.looking_for,
            availability_to_work: careerForm.availability_to_work,
            preferred_location: careerForm.preferred_location,
          }),
        ).unwrap();
        if (!(await loadCareerPreferences())) {
          throw new Error(
            "Career preferences were saved, but could not be refreshed.",
          );
        }
        setCareerDirty(false);
      }

      setFeedback({ kind: "success", message: "Profile changes saved." });
    } catch (error) {
      setFeedback({ kind: "error", message: errorMessage(error) });
    } finally {
      profileSaveLock.current = false;
      setSavingProfile(false);
    }
  };

  const submitEducation = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!educationReady || educationSaveLock.current || addingEducation) return;
    if (
      educationForm.endDate &&
      educationForm.endDate < educationForm.startDate
    ) {
      setFeedback({
        kind: "error",
        message: "Education end date must be on or after the start date.",
      });
      return;
    }

    educationSaveLock.current = true;
    setAddingEducation(true);
    setFeedback(null);
    try {
      await dispatch(
        addEducation({
          institution: educationForm.institution.trim(),
          degree: educationForm.degree.trim(),
          field_of_study: educationForm.fieldOfStudy.trim(),
          start_date: educationForm.startDate,
          end_date: educationForm.endDate || undefined,
        }),
      ).unwrap();
      setEducationForm(emptyEducation);
      if (!(await loadEducation())) {
        throw new Error("Education was added, but the list could not refresh.");
      }
      setFeedback({ kind: "success", message: "Education record added." });
    } catch (error) {
      setFeedback({ kind: "error", message: errorMessage(error) });
    } finally {
      educationSaveLock.current = false;
      setAddingEducation(false);
    }
  };

  const resetEmploymentForm = () => {
    setEmploymentForm(emptyEmployment);
    setSelectedCompany(null);
    setCompanyQuery("");
    setCompanyResults([]);
    setEditingEmploymentId(null);
  };

  const editEmploymentRecord = (record: EmploymentRecord) => {
    setEmploymentForm({
      jobTitle: record.job_title,
      employmentType: record.employment_type as EmploymentType,
      location: record.location ?? "",
      startDate: record.start_date,
      endDate: record.end_date ?? "",
      description: record.description ?? "",
    });
    setSelectedCompany(record.company);
    setCompanyQuery("");
    setEditingEmploymentId(record.id);
    setFeedback(null);
  };

  const submitEmployment = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (
      !employmentReady ||
      employmentSaveLock.current ||
      employmentBusy ||
      !selectedCompany
    ) {
      return;
    }
    if (
      employmentForm.endDate &&
      employmentForm.endDate < employmentForm.startDate
    ) {
      setFeedback({
        kind: "error",
        message: "Employment end date must be on or after the start date.",
      });
      return;
    }

    employmentSaveLock.current = true;
    setEmploymentBusy(true);
    setFeedback(null);
    const body = {
      company_id: selectedCompany.id,
      job_title: employmentForm.jobTitle.trim(),
      employment_type: employmentForm.employmentType,
      location: employmentForm.location.trim(),
      start_date: employmentForm.startDate,
      end_date: employmentForm.endDate || undefined,
      description: employmentForm.description.trim(),
    };
    const wasEditing = editingEmploymentId !== null;

    try {
      if (!wasEditing) {
        await dispatch(addEmployment(body)).unwrap();
      } else {
        await dispatch(
          updateEmployment({ id: editingEmploymentId, body }),
        ).unwrap();
      }
      resetEmploymentForm();
      if (!(await loadEmployments())) {
        throw new Error("Employment was saved, but the list could not refresh.");
      }
      setFeedback({
        kind: "success",
        message:
          wasEditing ? "Employment record updated." : "Employment record added.",
      });
    } catch (error) {
      setFeedback({ kind: "error", message: errorMessage(error) });
    } finally {
      employmentSaveLock.current = false;
      setEmploymentBusy(false);
    }
  };

  const removeEmployment = async (record: EmploymentRecord) => {
    if (
      !window.confirm(`Delete the ${record.job_title} employment record?`) ||
      employmentSaveLock.current ||
      employmentBusy
    ) {
      return;
    }

    employmentSaveLock.current = true;
    setEmploymentBusy(true);
    setFeedback(null);
    try {
      await dispatch(deleteEmployment(record.id)).unwrap();
      if (!(await loadEmployments())) {
        throw new Error("Employment was deleted, but the list could not refresh.");
      }
      if (editingEmploymentId === record.id) resetEmploymentForm();
      setFeedback({ kind: "success", message: "Employment record deleted." });
    } catch (error) {
      setFeedback({ kind: "error", message: errorMessage(error) });
    } finally {
      employmentSaveLock.current = false;
      setEmploymentBusy(false);
    }
  };

  const changePreferredLocation = (value: string) => {
    const next = uniqueValue(value, careerForm.preferred_location);
    if (next !== careerForm.preferred_location) {
      setCareerForm((current) => ({
        ...current,
        preferred_location: next,
      }));
      setCareerDirty(true);
      setNewLocation("");
    }
  };

  const saveDisabled =
    savingProfile ||
    (!skillsDirty && !careerDirty) ||
    (skillsDirty && !skillsReady) ||
    (careerDirty && !careerReady);

  return (
    <div className="w-full bg-white text-slate-900">
      <div className="flex flex-col gap-4 p-4 sm:p-6">
        {feedback && (
          <p
            className={`rounded-lg border px-3 py-2 text-sm ${
              feedback.kind === "error"
                ? "border-red-200 bg-red-50 text-red-700"
                : "border-green-200 bg-green-50 text-green-700"
            }`}
            role={feedback.kind === "error" ? "alert" : "status"}
          >
            {feedback.message}
          </p>
        )}

        <Section title="Personal details">
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="flex flex-col gap-2 text-sm font-medium">
              Handle
              <input className={inputClass} value={user?.handle ?? ""} disabled />
              <span className="text-xs font-normal text-slate-500">
                Your handle is read from your account. The API does not support
                editing it here.
              </span>
            </label>

            <label className="flex flex-col gap-2 text-sm font-medium">
              Email
              <input
                type="email"
                className={inputClass}
                value={user?.email ?? ""}
                disabled
              />
              <span className="text-xs font-normal text-slate-500">
                Email changes are not currently supported by the API.
              </span>
            </label>

            <label className="flex flex-col gap-2 text-sm font-medium">
              Phone
              <input className={inputClass} disabled />
              <span className="text-xs font-normal text-slate-500">
                Phone details cannot currently be saved.
              </span>
            </label>

            <label className="flex flex-col gap-2 text-sm font-medium">
              Location
              <input className={inputClass} disabled />
              <span className="text-xs font-normal text-slate-500">
                Profile location cannot currently be saved. Preferred job
                locations can be set below.
              </span>
            </label>
          </div>
        </Section>

        <Section title="Professional summary">
          <div className="flex flex-col gap-4">
            <label className="flex flex-col gap-2 text-sm font-medium">
              Headline
              <input className={inputClass} disabled />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              About me
              <textarea className={`${inputClass} resize-y`} rows={5} disabled />
              <span className="text-xs font-normal text-slate-500">
                Professional summary fields cannot currently be saved by the
                API.
              </span>
            </label>
          </div>
        </Section>

        <Section title="Key skills and languages">
          {!skillsReady && (
            <div className="mb-4 text-sm text-slate-600" role="status">
              {profile.skillsStatus === "loading"
                ? "Loading skills and languages..."
                : "Skills and languages have not loaded."}
              {loadErrors.skills && (
                <span className="ml-2 text-red-700">{loadErrors.skills}</span>
              )}
              {loadErrors.skills && (
                <button
                  className="ml-2 text-blue-700 underline"
                  type={BUTTON_TYPE}
                  onClick={() => void loadSkills()}
                >
                  Retry
                </button>
              )}
            </div>
          )}

          <div className="grid gap-5 md:grid-cols-2">
            <EditableTagList
              title="Skills"
              values={skills}
              value={newSkill}
              disabled={!skillsReady || savingProfile}
              onValueChange={setNewSkill}
              onAdd={addSkill}
              onRemove={(item: string) => {
                setSkills((current) =>
                  current.filter((value) => value !== item),
                );
                setSkillsDirty(true);
              }}
            />
            <EditableTagList
              title="Languages"
              values={languages}
              value={newLanguage}
              disabled={!skillsReady || savingProfile}
              onValueChange={setNewLanguage}
              onAdd={addLanguage}
              onRemove={(item: string) => {
                setLanguages((current) =>
                  current.filter((value) => value !== item),
                );
                setSkillsDirty(true);
              }}
            />
          </div>
          <p className="mt-3 text-xs text-slate-500">
            The API accepts up to 100 entries per list. Save changes below.
          </p>
        </Section>

        <Section title="Education">
          {!educationReady && (
            <div className="mb-4 text-sm text-slate-600" role="status">
              {profile.educationStatus === "loading"
                ? "Loading education records..."
                : "Education records have not loaded."}
              {loadErrors.education && (
                <span className="ml-2 text-red-700">
                  {loadErrors.education}
                </span>
              )}
              {loadErrors.education && (
                <button
                  className="ml-2 text-blue-700 underline"
                  type={BUTTON_TYPE}
                  onClick={() => void loadEducation()}
                >
                  Retry
                </button>
              )}
            </div>
          )}

          {educationReady && educationRecords.length > 0 && (
            <ul className="mb-5 flex flex-col gap-3">
              {educationRecords.map((record) => (
                <li
                  key={record.id}
                  className="rounded-lg border border-slate-200 p-4"
                >
                  <p className="font-semibold text-slate-900">
                    {record.degree} · {record.field_of_study}
                  </p>
                  <p className="text-sm text-slate-600">
                    {record.institution}
                  </p>
                  <p className="mt-1 text-xs text-slate-500">
                    {record.start_date}
                    {record.end_date ? ` — ${record.end_date}` : " — Present"}
                  </p>
                </li>
              ))}
            </ul>
          )}

          <form
            className="grid gap-4 sm:grid-cols-2"
            onSubmit={submitEducation}
          >
            <label className="flex flex-col gap-2 text-sm font-medium sm:col-span-2">
              Institution
              <input
                className={inputClass}
                maxLength={255}
                required
                value={educationForm.institution}
                disabled={!educationReady || addingEducation}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEducationForm((current) => ({
                    ...current,
                    institution: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Degree
              <input
                className={inputClass}
                maxLength={255}
                required
                value={educationForm.degree}
                disabled={!educationReady || addingEducation}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEducationForm((current) => ({
                    ...current,
                    degree: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Field of study
              <input
                className={inputClass}
                maxLength={255}
                required
                value={educationForm.fieldOfStudy}
                disabled={!educationReady || addingEducation}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEducationForm((current) => ({
                    ...current,
                    fieldOfStudy: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Start date
              <input
                className={inputClass}
                type="date"
                required
                value={educationForm.startDate}
                disabled={!educationReady || addingEducation}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEducationForm((current) => ({
                    ...current,
                    startDate: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              End date (optional)
              <input
                className={inputClass}
                type="date"
                min={educationForm.startDate || undefined}
                value={educationForm.endDate}
                disabled={!educationReady || addingEducation}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEducationForm((current) => ({
                    ...current,
                    endDate: event.target.value,
                  }))
                }
              />
            </label>
            <div className="sm:col-span-2">
              <button
                className="rounded-lg border border-blue-600 px-4 py-2.5 text-sm font-semibold text-blue-600 hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-50"
                type={SUBMIT_TYPE}
                disabled={!educationReady || addingEducation}
              >
                {addingEducation ? "Adding..." : "Add education"}
              </button>
              <p className="mt-2 text-xs text-slate-500">
                Existing education records can be viewed and new records added.
                The API does not currently support editing or deleting them.
              </p>
            </div>
          </form>
        </Section>

        <Section title="Employment">
          {!employmentReady && (
            <div className="mb-4 text-sm text-slate-600" role="status">
              {profile.employmentStatus === "loading"
                ? "Loading employment records..."
                : "Employment records have not loaded."}
              {loadErrors.employment && (
                <span className="ml-2 text-red-700">
                  {loadErrors.employment}
                </span>
              )}
              {loadErrors.employment && (
                <button
                  className="ml-2 text-blue-700 underline"
                  type={BUTTON_TYPE}
                  onClick={() => void loadEmployments()}
                >
                  Retry
                </button>
              )}
            </div>
          )}

          {employmentReady && employmentRecords.length > 0 && (
            <ul className="mb-5 flex flex-col gap-3">
              {employmentRecords.map((record) => (
                <li
                  key={record.id}
                  className="flex flex-col gap-3 rounded-lg border border-slate-200 p-4 sm:flex-row sm:items-start sm:justify-between"
                >
                  <div>
                    <p className="font-semibold text-slate-900">
                      {record.job_title}
                    </p>
                    <p className="text-sm text-slate-600">
                      {record.company?.name} · {record.employment_type}
                    </p>
                    <p className="mt-1 text-xs text-slate-500">
                      {record.start_date}
                      {record.end_date ? ` — ${record.end_date}` : " — Present"}
                      {record.location ? ` · ${record.location}` : ""}
                    </p>
                    {record.description && (
                      <p className="mt-2 whitespace-pre-wrap text-sm text-slate-600">
                        {record.description}
                      </p>
                    )}
                  </div>
                  <div className="flex shrink-0 gap-2">
                    <button
                      className="rounded-lg border border-slate-300 px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                      type={BUTTON_TYPE}
                      disabled={employmentBusy}
                      onClick={() => editEmploymentRecord(record)}
                    >
                      Edit
                    </button>
                    <button
                      className="rounded-lg border border-red-300 px-3 py-2 text-sm font-medium text-red-700 hover:bg-red-50 disabled:opacity-50"
                      type={BUTTON_TYPE}
                      disabled={employmentBusy}
                      onClick={() => void removeEmployment(record)}
                    >
                      Delete
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}

          <form className="grid gap-4 sm:grid-cols-2" onSubmit={submitEmployment}>
            <div className="flex flex-col gap-2 text-sm font-medium sm:col-span-2">
              Company
              {selectedCompany ? (
                <div className="flex items-center justify-between rounded-lg border border-slate-300 bg-slate-50 px-3 py-2.5">
                  <span>{selectedCompany.name}</span>
                  <button
                    className="text-sm font-medium text-blue-700 underline"
                    type={BUTTON_TYPE}
                    disabled={!employmentReady || employmentBusy}
                    onClick={() => setSelectedCompany(null)}
                  >
                    Change
                  </button>
                </div>
              ) : (
                <>
                  <input
                    className={inputClass}
                    placeholder="Search companies"
                    value={companyQuery}
                    disabled={!employmentReady || employmentBusy}
                    onChange={(event: ChangeEvent<HTMLInputElement>) =>
                      setCompanyQuery(event.target.value)
                    }
                  />
                  {companySearchLoading && (
                    <span className="text-xs text-slate-500" role="status">
                      Searching companies...
                    </span>
                  )}
                  {companySearchError && (
                    <span className="text-xs text-red-700" role="alert">
                      {companySearchError}
                    </span>
                  )}
                  {companyResults.length > 0 && (
                    <ul className="max-h-48 overflow-y-auto rounded-lg border border-slate-200">
                      {companyResults.map((company) => (
                        <li key={company.id}>
                          <button
                            className="w-full px-3 py-2 text-left text-sm hover:bg-blue-50"
                            type={BUTTON_TYPE}
                            onClick={() => {
                              setSelectedCompany(company);
                              setCompanyQuery("");
                              setCompanyResults([]);
                            }}
                          >
                            {company.name}
                            {company.industry ? ` · ${company.industry}` : ""}
                          </button>
                        </li>
                      ))}
                    </ul>
                  )}
                </>
              )}
            </div>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Job title
              <input
                className={inputClass}
                maxLength={255}
                required
                value={employmentForm.jobTitle}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    jobTitle: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Employment type
              <select
                className={inputClass}
                required
                value={employmentForm.employmentType}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLSelectElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    employmentType: event.target.value as EmploymentType,
                  }))
                }
              >
                <option value="full_time">Full time</option>
                <option value="part_time">Part time</option>
                <option value="self_employed">Self employed</option>
                <option value="freelance">Freelance</option>
                <option value="internship">Internship</option>
                <option value="contract">Contract</option>
                <option value="apprenticeship">Apprenticeship</option>
              </select>
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Location (optional)
              <input
                className={inputClass}
                maxLength={255}
                value={employmentForm.location}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    location: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              Start date
              <input
                className={inputClass}
                type="date"
                required
                value={employmentForm.startDate}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    startDate: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium">
              End date (optional)
              <input
                className={inputClass}
                type="date"
                min={employmentForm.startDate || undefined}
                value={employmentForm.endDate}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLInputElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    endDate: event.target.value,
                  }))
                }
              />
            </label>
            <label className="flex flex-col gap-2 text-sm font-medium sm:col-span-2">
              Description (optional)
              <textarea
                className={`${inputClass} resize-y`}
                rows={3}
                value={employmentForm.description}
                disabled={!employmentReady || employmentBusy}
                onChange={(event: ChangeEvent<HTMLTextAreaElement>) =>
                  setEmploymentForm((current) => ({
                    ...current,
                    description: event.target.value,
                  }))
                }
              />
            </label>
            <div className="flex gap-2 sm:col-span-2">
              <button
                className="rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
                type={SUBMIT_TYPE}
                disabled={
                  !employmentReady || employmentBusy || !selectedCompany
                }
              >
                {employmentBusy
                  ? editingEmploymentId === null
                    ? "Saving..."
                    : "Updating..."
                  : editingEmploymentId === null
                    ? "Add employment"
                    : "Update employment"}
              </button>
              {editingEmploymentId !== null && (
                <button
                  className="rounded-lg border border-slate-300 px-4 py-2.5 text-sm font-medium text-slate-700 hover:bg-slate-50"
                  type={BUTTON_TYPE}
                  disabled={employmentBusy}
                  onClick={resetEmploymentForm}
                >
                  Cancel edit
                </button>
              )}
            </div>
          </form>
        </Section>

        <Section title="Career preferences">
          {!careerReady && (
            <div className="mb-4 text-sm text-slate-600" role="status">
              {profile.careerStatus === "loading"
                ? "Loading career preferences..."
                : "Career preferences have not loaded."}
              {loadErrors.career && (
                <span className="ml-2 text-red-700">{loadErrors.career}</span>
              )}
              {loadErrors.career && (
                <button
                  className="ml-2 text-blue-700 underline"
                  type={BUTTON_TYPE}
                  onClick={() => void loadCareerPreferences()}
                >
                  Retry
                </button>
              )}
            </div>
          )}
          <div className="flex flex-col gap-5">
            <fieldset disabled={!careerReady || savingProfile}>
              <legend className="mb-2 text-sm font-medium text-slate-900">
                What are you looking for?
              </legend>
              <div className="flex flex-wrap gap-4">
                {(["jobs", "internships"] as const).map((value) => (
                  <label
                    className="inline-flex items-center gap-2 text-sm text-slate-700"
                    key={value}
                  >
                    <input
                      type="checkbox"
                      checked={careerForm.looking_for.includes(value)}
                      onChange={() => toggleLookingFor(value)}
                    />
                    {value === "jobs" ? "Jobs" : "Internships"}
                  </label>
                ))}
              </div>
            </fieldset>
            <label className="flex max-w-md flex-col gap-2 text-sm font-medium">
              Availability to work
              <select
                className={inputClass}
                value={careerForm.availability_to_work}
                disabled={!careerReady || savingProfile}
                onChange={(event: ChangeEvent<HTMLSelectElement>) => {
                  setCareerForm((current) => ({
                    ...current,
                    availability_to_work: event.target.value,
                  }));
                  setCareerDirty(true);
                }}
              >
                <option value="">Select availability</option>
                <option value="1_month">Within 1 month</option>
                <option value="2_months">Within 2 months</option>
                <option value="3_months">Within 3 months</option>
                <option value="more_than_3_months">More than 3 months</option>
              </select>
            </label>
            <div>
              <label className="flex max-w-md flex-col gap-2 text-sm font-medium">
                Preferred locations
                <div className="flex gap-2">
                  <input
                    className={inputClass}
                    maxLength={100}
                    placeholder="Add a city or region"
                    value={newLocation}
                    disabled={!careerReady || savingProfile}
                    onChange={(event: ChangeEvent<HTMLInputElement>) =>
                      setNewLocation(event.target.value)
                    }
                    onKeyDown={(event: KeyboardEvent<HTMLInputElement>) => {
                      if (event.key === "Enter") {
                        event.preventDefault();
                        changePreferredLocation(newLocation);
                      }
                    }}
                  />
                  <button
                    className="shrink-0 rounded-lg border border-blue-600 px-4 py-2.5 text-sm font-semibold text-blue-600 hover:bg-blue-50 disabled:opacity-50"
                    type={BUTTON_TYPE}
                    disabled={!careerReady || savingProfile || !newLocation.trim()}
                    onClick={() => changePreferredLocation(newLocation)}
                  >
                    Add
                  </button>
                </div>
              </label>
              {careerForm.preferred_location.length > 0 && (
                <ul className="mt-3 flex flex-wrap gap-2">
                  {careerForm.preferred_location.map((location) => (
                    <li
                      className="inline-flex items-center gap-2 rounded-full bg-blue-50 px-3 py-1.5 text-sm font-medium text-blue-700"
                      key={location}
                    >
                      {location}
                      <button
                        type={BUTTON_TYPE}
                        aria-label={`Remove ${location}`}
                        disabled={savingProfile}
                        className="rounded-full p-1 hover:bg-blue-100 disabled:opacity-50"
                        onClick={() => {
                          setCareerForm((current) => ({
                            ...current,
                            preferred_location:
                              current.preferred_location.filter(
                                (item) => item !== location,
                              ),
                          }));
                          setCareerDirty(true);
                        }}
                      >
                        <X size={14} />
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
          <p className="mt-3 text-xs text-slate-500">
            Select at least one opportunity type and preferred location before
            saving. Availability values match the backend API.
          </p>
        </Section>

        <Section title="Resume">
          <input
            type="file"
            aria-label="Upload resume"
            accept=".pdf,.doc,.docx"
            disabled
            className="block w-full text-sm text-slate-500 file:mr-3 file:cursor-not-allowed file:rounded-lg file:border file:border-slate-300 file:bg-white file:px-4 file:py-2 file:text-sm file:font-medium file:text-slate-700"
          />
          <p className="mt-2 text-xs text-slate-500">
            Resume upload is not currently supported by the backend API.
          </p>
        </Section>
      </div>

      <div className="sticky bottom-0 flex justify-end border-t border-slate-200 bg-white px-6 py-4">
        <button
          type={BUTTON_TYPE}
          onClick={() => void saveProfileChanges()}
          disabled={saveDisabled}
          className="rounded-lg bg-blue-600 px-6 py-2.5 text-sm font-semibold text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {savingProfile ? "Saving..." : "Save changes"}
        </button>
      </div>
    </div>
  );
}
