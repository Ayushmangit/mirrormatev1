import { Route, Routes } from "react-router-dom";
import Home from "../pages/Home";
import Landing from "../pages/Landing";
import Login from "../pages/Login";
import Profile from "../pages/Profile";
import Register from "../pages/Register";
import { ProtectedRoute, PublicOnlyRoute } from "./ProtectedRoute";
import Discover from "../pages/Discover";
import Edit from "../pages/Edit";

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<PublicOnlyRoute />}>
        <Route path="/" element={<Landing />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
      </Route>
      <Route element={<ProtectedRoute />}>
        <Route path="/home" element={<Home />} />
        <Route path="/u/:handle" element={<Profile />} />
        <Route path="/discover" element={<Discover />} />
        <Route path="/edit" element={<Edit />} />
      </Route>
      <Route
        path="*"
        element={
          <p>
            Page not found. <a href="/">Go back</a>
          </p>
        }
      />
    </Routes>
  );
}
