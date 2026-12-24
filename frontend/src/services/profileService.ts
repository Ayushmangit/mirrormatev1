import { http } from "./http";

export const profileService = {
  // Skills and Languages

  getSkills: () => http.get("/skills/").then((r) => r.data.data),

  updateSkills: (body: { skills: string[]; language: string[] }) =>
    http.put("/skills/", body).then((r) => r.data.data),

  // Education

  getEducation: () => http.get("/education/").then((r) => r.data.data),

  addEducation: (body: object) =>
    http.post("/education/", body).then((r) => r.data.data),

  // Employment

  getEmployments: (handle: string) =>
    http
      .get(`/users/${encodeURIComponent(handle)}/employments`)
      .then((r) => r.data.data),

  getEmployment: (id: number) =>
    http.get(`/employments/${id}`).then((r) => r.data.data),

  addEmployment: (body: object) =>
    http.post("/employments/", body).then((r) => r.data.data),

  updateEmployment: (id: number, body: object) =>
    http.put(`/employments/${id}`, body).then((r) => r.data.data),

  deleteEmployment: (id: number) => http.delete(`/employments/${id}`),

  // Companies

  searchCompanies: (query: string) =>
    http
      .get("/companies/search", {
        params: { q: query, limit: 10 },
      })
      .then((r) => r.data.data),

  createCompany: (body: object) =>
    http.post("/companies/", body).then((r) => r.data.data),

  // Career Preferences

  getCareerPreferences: () =>
    http.get("/users/me/career-preferences").then((r) => r.data.data),

  updateCareerPreferences: (body: object) =>
    http.put("/users/me/career-preferences", body).then((r) => r.data.data),
};
