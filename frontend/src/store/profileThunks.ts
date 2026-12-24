import { createAsyncThunk } from "@reduxjs/toolkit";
import { profileService } from "../services/profileService";
import { toApiError } from "../services/http";

// Skills and Languages

export const getSkills = createAsyncThunk(
  "profile/getSkills",
  async (_, { rejectWithValue }) => {
    try {
      return await profileService.getSkills();
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const updateSkills = createAsyncThunk(
  "profile/updateSkills",
  async (
    body: Parameters<typeof profileService.updateSkills>[0],
    { rejectWithValue },
  ) => {
    try {
      return await profileService.updateSkills(body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

// Education

export const getEducation = createAsyncThunk(
  "profile/getEducation",
  async (_, { rejectWithValue }) => {
    try {
      return await profileService.getEducation();
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const addEducation = createAsyncThunk(
  "profile/addEducation",
  async (
    body: Parameters<typeof profileService.addEducation>[0],
    { rejectWithValue },
  ) => {
    try {
      return await profileService.addEducation(body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

// Employment

export const getEmployments = createAsyncThunk(
  "profile/getEmployments",
  async (handle: string, { rejectWithValue }) => {
    try {
      return await profileService.getEmployments(handle);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const addEmployment = createAsyncThunk(
  "profile/addEmployment",
  async (
    body: Parameters<typeof profileService.addEmployment>[0],
    { rejectWithValue },
  ) => {
    try {
      return await profileService.addEmployment(body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const updateEmployment = createAsyncThunk(
  "profile/updateEmployment",
  async (
    {
      id,
      body,
    }: {
      id: Parameters<typeof profileService.updateEmployment>[0];
      body: Parameters<typeof profileService.updateEmployment>[1];
    },
    { rejectWithValue },
  ) => {
    try {
      return await profileService.updateEmployment(id, body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const deleteEmployment = createAsyncThunk(
  "profile/deleteEmployment",
  async (
    id: Parameters<typeof profileService.deleteEmployment>[0],
    { rejectWithValue },
  ) => {
    try {
      await profileService.deleteEmployment(id);
      return id;
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

// Companies

export const searchCompanies = createAsyncThunk(
  "profile/searchCompanies",
  async (query: string, { rejectWithValue }) => {
    try {
      return await profileService.searchCompanies(query);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const createCompany = createAsyncThunk(
  "profile/createCompany",
  async (
    body: Parameters<typeof profileService.createCompany>[0],
    { rejectWithValue },
  ) => {
    try {
      return await profileService.createCompany(body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

// Career Preferences

export const getCareerPreferences = createAsyncThunk(
  "profile/getCareerPreferences",
  async (_, { rejectWithValue }) => {
    try {
      return await profileService.getCareerPreferences();
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);

export const updateCareerPreferences = createAsyncThunk(
  "profile/updateCareerPreferences",
  async (
    body: Parameters<typeof profileService.updateCareerPreferences>[0],
    { rejectWithValue },
  ) => {
    try {
      return await profileService.updateCareerPreferences(body);
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
);
