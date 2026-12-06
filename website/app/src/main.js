import { ViteSSG } from "vite-ssg";

import VueLazyload from "vue3-lazyload";



import "./index.scss";

import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";
import { library } from "@fortawesome/fontawesome-svg-core";
import {
  faDiscord,
  faPatreon,
  faPaypal,
  faStripe,
  faUnsplash,
  faYoutube,
} from "@fortawesome/free-brands-svg-icons";
library.add(faDiscord, faPatreon, faPaypal, faStripe, faUnsplash, faYoutube);

import {
  faArrowsRotate as fasArrowsRotate,
  faArrowTrendDown as fasArrowTrendDown,
  faArrowTrendUp as fasArrowTrendUp,
  faAt as fasAt,
  faBook as fasBook,
  faBoxesPacking as fasBoxesPacking,
  faChartLine as fasChartLine,
  faCheck as fasCheck,
  faChevronDown as fasChevronDown,
  faChevronUp as fasChevronUp,
  faCircle as fasCircle,
  faCircleQuestion as fasCircleQuestion,
  faClose as fasClose,
  faCog as fasCog,
  faDoorClosed as fasDoorClosed,
  faDoorOpen as fasDoorOpen,
  faDownLong as fasDownLong,
  faEye as fasEye,
  faFaceLaugh as fasFaceLaugh,
  faFileImage as fasFileImage,
  faGift as fasGift,
  faGripVertical as fasGripVertical,
  faHashtag as fasHashtag,
  faHeart as fasHeart,
  faHeartPulse as fasHeartPulse,
  faHouseBlank as fasHouseBlank,
  faImage as fasImage,
  faImages as fasImages,
  faInfo as fasInfo,
  faLifeRing as fasLifeRing,
  faListCheck as fasListCheck,
  faListOl as fasListOl,
  faMicrophoneLines as fasMicrophoneLines,
  faMoon as fasMoon,
  faMousePointer as fasMousePointer,
  faPaintRoller as fasPaintRoller,
  faPenToSquare as fasPenToSquare,
  faPersonCircleQuestion as fasPersonCircleQuestion,
  faPhotoFilm as fasPhotoFilm,
  faPlugCircleBolt as fasPlugCircleBolt,
  faPlugCirclePlus as fasPlugCirclePlus,
  faPlus as fasPlus,
  faRobot as fasRobot,
  faRotateRight as fasRotateRight,
  faShield as fasShield,
  faSmilePlus as fasSmilePlus,
  faSquare as fasSquare,
  faSquarePollHorizontal as fasSquarePollHorizontal,
  faSun as fasSun,
  faTachographDigital as fasTachographDigital,
  faTag as fasTag,
  faText as fasText,
  faToolbox as fasToolbox,
  faTriangleExclamation as fasTriangleExclamation,
  faTurnDown as fasTurnDown,
  faTurnUp as fasTurnUp,
  faUpLong as fasUpLong,
  faUser as fasUser,
  faUserCheck as fasUserCheck,
  faUserClock as fasUserClock,
  faUserGroup as fasUserGroup,
  faUserMinus as fasUserMinus,
  faUserPlus as fasUserPlus,
  faUserShield as fasUserShield,
  faWrench as fasWrench,
} from "@fortawesome/pro-solid-svg-icons";
import {
  faChartLine as farChartLine,
  faCopy as farCopy,
  faDoorClosed as farDoorClosed,
  faGift as farGift,
  faHeart as farHeart,
  faHouseBlank as farHouseBlank,
  faListCheck as farListCheck,
  faListOl as farListOl,
  faMicrophoneLines as farMicrophoneLines,
  faRobot as farRobot,
  faSmilePlus as farSmilePlus,
  faSquarePollHorizontal as farSquarePollHorizontal,
  faTag as farTag,
  faUserCheck as farUserCheck,
  faUserClock as farUserClock,
  faUserGroup as farUserGroup,
  faUserMinus as farUserMinus,
  faUserPlus as farUserPlus,
  faWrench as farWrench,
} from "@fortawesome/pro-regular-svg-icons";
import {
  faBadgeCheck as falBadgeCheck,
} from "@fortawesome/sharp-light-svg-icons";
import {
  faPersonDigging as fadPersonDigging
} from "@fortawesome/pro-duotone-svg-icons";
import { createAppStore } from "./store";
import { routes, scrollBehavior } from "./router";
import App from "./App.vue";

library.add(
  fasArrowsRotate,
  fasArrowTrendDown,
  fasArrowTrendUp,
  fasAt,
  fasBook,
  fasBoxesPacking,
  fasChartLine,
  fasCheck,
  fasChevronDown,
  fasChevronUp,
  fasCircle,
  fasCircleQuestion,
  fasClose,
  fasCog,
  fasDoorClosed,
  fasDoorOpen,
  fasDownLong,
  fasEye,
  fasFaceLaugh,
  fasFileImage,
  fasGift,
  fasGripVertical,
  fasHashtag,
  fasHeart,
  fasHeartPulse,
  fasHouseBlank,
  fasImage,
  fasImages,
  fasInfo,
  fasLifeRing,
  fasListCheck,
  fasListOl,
  fasMicrophoneLines,
  fasMoon,
  fasMousePointer,
  fasPaintRoller,
  fasPenToSquare,
  fasPersonCircleQuestion,
  fasPhotoFilm,
  fasPlugCircleBolt,
  fasPlugCirclePlus,
  fasPlus,
  fasRobot,
  fasRotateRight,
  fasShield,
  fasSmilePlus,
  fasSquare,
  fasSquarePollHorizontal,
  fasSun,
  fasTachographDigital,
  fasTag,
  fasText,
  fasToolbox,
  fasTriangleExclamation,
  fasTurnDown,
  fasTurnUp,
  fasUpLong,
  fasUser,
  fasUserCheck,
  fasUserClock,
  fasUserGroup,
  fasUserMinus,
  fasUserPlus,
  fasUserShield,
  fasWrench,

  farChartLine,
  farCopy,
  farDoorClosed,
  farGift,
  farHeart,
  farHouseBlank,
  farListCheck,
  farListOl,
  farMicrophoneLines,
  farRobot,
  farSmilePlus,
  farSquarePollHorizontal,
  farTag,
  farUserCheck,
  farUserClock,
  farUserGroup,
  farUserMinus,
  farUserPlus,
  farWrench,

  fadPersonDigging,

  falBadgeCheck,
);

export const createApp = ViteSSG(
  App,
  { routes, scrollBehavior },
  ({ app, isClient }) => {
    const store = createAppStore();

    if (isClient) {
      if ("scrollRestoration" in history) {
        history.scrollRestoration = "manual";
      }

      // Pages that are not pre-rendered (e.g. the dashboard) are served the
      // pre-rendered home page as a fallback, so discard that markup rather
      // than hydrating it with a different route.
      const container = document.getElementById("app");
      const normalize = (path) => path.replace(/(.)\/+$/, "$1");
      if (
        container &&
        normalize(container.dataset.ssgPath || "") !==
          normalize(window.location.pathname)
      ) {
        container.innerHTML = "";
      }
    }

    app
      .component("font-awesome-icon", FontAwesomeIcon)
      .use(VueLazyload)
      .use(store);
  },
  { hydration: true },
);
