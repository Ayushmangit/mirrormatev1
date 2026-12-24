import { createSlice, isAnyOf } from "@reduxjs/toolkit";

import {
  getSkills,
  updateSkills,
  getEducation,
  addEducation,
  getEmployments,
  addEmployment,
  updateEmployment,
  deleteEmployment,
  searchCompanies,
  createCompany,
  getCareerPreferences,
  updateCareerPreferences,
} from "./profileThunks";

import { logout } from "./authSlice";

import type { profileService } from "../services/profileService";

type Status = "idle" | "loading" | "succeeded" | "failed";

type ProfileResponse<T extends keyof typeof profileService> = Awaited<
  ReturnType<(typeof profileService)[T]>
>;

interface ProfileState {
  skills: ProfileResponse<"getSkills"> | null;
  education: ProfileResponse<"getEducation"> | null;
  employments: ProfileResponse<"getEmployments"> | null;
  companies: ProfileResponse<"searchCompanies"> | null;
  careerPreferences: ProfileResponse<"getCareerPreferences"> | null;

  skillsStatus: Status;
  educationStatus: Status;
  employmentStatus: Status;
  companyStatus: Status;
  careerStatus: Status;

  updateSkillsStatus: Status;
  addEducationStatus: Status;
  addEmploymentStatus: Status;
  updateEmploymentStatus: Status;
  deleteEmploymentStatus: Status;
  createCompanyStatus: Status;
  updateCareerStatus: Status;

  error: string | null;
}

const initialState: ProfileState = {
  skills: null,
  education: null,
  employments: null,
  companies: null,
  careerPreferences: null,

  skillsStatus: "idle",
  educationStatus: "idle",
  employmentStatus: "idle",
  companyStatus: "idle",
  careerStatus: "idle",

  updateSkillsStatus: "idle",
  addEducationStatus: "idle",
  addEmploymentStatus: "idle",
  updateEmploymentStatus: "idle",
  deleteEmploymentStatus: "idle",
  createCompanyStatus: "idle",
  updateCareerStatus: "idle",

  error: null,
};

const profileSlice = createSlice({
  name: "profile",
  initialState,

  reducers: {
    clearProfile: () => initialState,

    clearProfileError: (state) => {
      state.error = null;
    },
  },

  extraReducers: (builder) => {
    builder

      // Skills and Languages

      .addCase(getSkills.pending, (state) => {
        state.skillsStatus = "loading";
        state.error = null;
      })

      .addCase(getSkills.fulfilled, (state, action) => {
        state.skillsStatus = "succeeded";
        state.skills = action.payload;
      })

      .addCase(getSkills.rejected, (state) => {
        state.skillsStatus = "failed";
      })

      .addCase(updateSkills.pending, (state) => {
        state.updateSkillsStatus = "loading";
        state.error = null;
      })

      .addCase(updateSkills.fulfilled, (state) => {
        state.updateSkillsStatus = "succeeded";
      })

      .addCase(updateSkills.rejected, (state) => {
        state.updateSkillsStatus = "failed";
      })

      // Education

      .addCase(getEducation.pending, (state) => {
        state.educationStatus = "loading";
        state.error = null;
      })

      .addCase(getEducation.fulfilled, (state, action) => {
        state.educationStatus = "succeeded";
        state.education = action.payload;
      })

      .addCase(getEducation.rejected, (state) => {
        state.educationStatus = "failed";
      })

      .addCase(addEducation.pending, (state) => {
        state.addEducationStatus = "loading";
        state.error = null;
      })

      .addCase(addEducation.fulfilled, (state) => {
        state.addEducationStatus = "succeeded";
      })

      .addCase(addEducation.rejected, (state) => {
        state.addEducationStatus = "failed";
      })

      // Employment

      .addCase(getEmployments.pending, (state) => {
        state.employmentStatus = "loading";
        state.error = null;
        state.employments = null;
      })

      .addCase(getEmployments.fulfilled, (state, action) => {
        state.employmentStatus = "succeeded";
        state.employments = action.payload;
      })

      .addCase(getEmployments.rejected, (state) => {
        state.employmentStatus = "failed";
      })

      .addCase(addEmployment.pending, (state) => {
        state.addEmploymentStatus = "loading";
        state.error = null;
      })

      .addCase(addEmployment.fulfilled, (state) => {
        state.addEmploymentStatus = "succeeded";
      })

      .addCase(addEmployment.rejected, (state) => {
        state.addEmploymentStatus = "failed";
      })

      .addCase(updateEmployment.pending, (state) => {
        state.updateEmploymentStatus = "loading";
        state.error = null;
      })

      .addCase(updateEmployment.fulfilled, (state) => {
        state.updateEmploymentStatus = "succeeded";
      })

      .addCase(updateEmployment.rejected, (state) => {
        state.updateEmploymentStatus = "failed";
      })

      .addCase(deleteEmployment.pending, (state) => {
        state.deleteEmploymentStatus = "loading";
        state.error = null;
      })

      .addCase(deleteEmployment.fulfilled, (state) => {
        state.deleteEmploymentStatus = "succeeded";
      })

      .addCase(deleteEmployment.rejected, (state) => {
        state.deleteEmploymentStatus = "failed";
      })

      // Companies

      .addCase(searchCompanies.pending, (state) => {
        state.companyStatus = "loading";
        state.error = null;
      })

      .addCase(searchCompanies.fulfilled, (state, action) => {
        state.companyStatus = "succeeded";
        state.companies = action.payload;
      })

      .addCase(searchCompanies.rejected, (state) => {
        state.companyStatus = "failed";
      })

      .addCase(createCompany.pending, (state) => {
        state.createCompanyStatus = "loading";
        state.error = null;
      })

      .addCase(createCompany.fulfilled, (state) => {
        state.createCompanyStatus = "succeeded";
      })

      .addCase(createCompany.rejected, (state) => {
        state.createCompanyStatus = "failed";
      })

      // Career Preferences

      .addCase(getCareerPreferences.pending, (state) => {
        state.careerStatus = "loading";
        state.error = null;
      })

      .addCase(getCareerPreferences.fulfilled, (state, action) => {
        state.careerStatus = "succeeded";
        state.careerPreferences = action.payload;
      })

      .addCase(getCareerPreferences.rejected, (state) => {
        state.careerStatus = "failed";
      })

      .addCase(updateCareerPreferences.pending, (state) => {
        state.updateCareerStatus = "loading";
        state.error = null;
      })

      .addCase(updateCareerPreferences.fulfilled, (state) => {
        state.updateCareerStatus = "succeeded";
      })

      .addCase(updateCareerPreferences.rejected, (state) => {
        state.updateCareerStatus = "failed";
      })

      // Clear profile data on logout

      .addCase(logout, () => initialState)

      // Common error handling

      .addMatcher(
        isAnyOf(
          getSkills.rejected,
          updateSkills.rejected,
          getEducation.rejected,
          addEducation.rejected,
          getEmployments.rejected,
          addEmployment.rejected,
          updateEmployment.rejected,
          deleteEmployment.rejected,
          searchCompanies.rejected,
          createCompany.rejected,
          getCareerPreferences.rejected,
          updateCareerPreferences.rejected,
        ),

        (state, action) => {
          state.error =
            typeof action.payload === "string"
              ? action.payload
              : (action.error.message ?? "Something went wrong.");
        },
      );
  },
});

export const { clearProfile, clearProfileError } = profileSlice.actions;

export default profileSlice.reducer;
