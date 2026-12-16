package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * An automation&apos;s engagement figures over its whole history and its results over a period
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationReport implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationReport} and sets the default values.
     */
    public AutomationReport() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationReport}
     */
    @jakarta.annotation.Nonnull
    public static AutomationReport createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationReport();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the bounced property value. Messages the provider reported bounced, read from the delivery result stamped on each message
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getBounced() {
        return this.backingStore.get("bounced");
    }
    /**
     * Gets the captured property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the clicks property value. Clicks recorded on the automation&apos;s emails, every click counted
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getClicks() {
        return this.backingStore.get("clicks");
    }
    /**
     * Gets the complained property value. Messages a recipient complained about, read from the delivery result stamped on each message
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getComplained() {
        return this.backingStore.get("complained");
    }
    /**
     * Gets the delivered property value. Messages the provider reported delivered, read from the delivery result stamped on each message
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDelivered() {
        return this.backingStore.get("delivered");
    }
    /**
     * Gets the enrollSteps property value. Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
     * @return a {@link java.util.List<AutomationEnrollFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationEnrollFigures> getEnrollSteps() {
        return this.backingStore.get("enrollSteps");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(21);
        deserializerMap.put("bounced", (n) -> { this.setBounced(n.getIntegerValue()); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getIntegerValue()); });
        deserializerMap.put("clicks", (n) -> { this.setClicks(n.getIntegerValue()); });
        deserializerMap.put("complained", (n) -> { this.setComplained(n.getIntegerValue()); });
        deserializerMap.put("delivered", (n) -> { this.setDelivered(n.getIntegerValue()); });
        deserializerMap.put("enrollSteps", (n) -> { this.setEnrollSteps(n.getCollectionOfObjectValues(AutomationEnrollFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("links", (n) -> { this.setLinks(n.getCollectionOfObjectValues(LinkClicks::createFromDiscriminatorValue)); });
        deserializerMap.put("machineOpens", (n) -> { this.setMachineOpens(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("notifySteps", (n) -> { this.setNotifySteps(n.getCollectionOfObjectValues(AutomationNotifyFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("opens", (n) -> { this.setOpens(n.getObjectValue(OpenCount::createFromDiscriminatorValue)); });
        deserializerMap.put("optOutSteps", (n) -> { this.setOptOutSteps(n.getCollectionOfObjectValues(AutomationOptOutFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("paths", (n) -> { this.setPaths(n.getCollectionOfObjectValues(AutomationPathFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("results", (n) -> { this.setResults(n.getObjectValue(AutomationResults::createFromDiscriminatorValue)); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getObjectValue(MessageRevenue::createFromDiscriminatorValue)); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("setFieldSteps", (n) -> { this.setSetFieldSteps(n.getCollectionOfObjectValues(AutomationSetFieldFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("splits", (n) -> { this.setSplits(n.getCollectionOfObjectValues(AutomationSplitFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("steps", (n) -> { this.setSteps(n.getCollectionOfObjectValues(AutomationStepFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribed", (n) -> { this.setUnsubscribed(n.getObjectValue(AutomationUnsubscribed::createFromDiscriminatorValue)); });
        deserializerMap.put("versionSteps", (n) -> { this.setVersionSteps(n.getCollectionOfObjectValues(AutomationVersionStepFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("waitUntilSteps", (n) -> { this.setWaitUntilSteps(n.getCollectionOfObjectValues(AutomationWaitUntilFigures::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the links property value. One entry per clicked link, most clicked first
     * @return a {@link java.util.List<LinkClicks>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<LinkClicks> getLinks() {
        return this.backingStore.get("links");
    }
    /**
     * Gets the machineOpens property value. Machine opens recorded on the automation&apos;s emails, every open counted
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getMachineOpens() {
        return this.backingStore.get("machineOpens");
    }
    /**
     * Gets the notifySteps property value. Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
     * @return a {@link java.util.List<AutomationNotifyFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationNotifyFigures> getNotifySteps() {
        return this.backingStore.get("notifySteps");
    }
    /**
     * Gets the opens property value. Human opens recorded on the automation&apos;s emails, every open counted
     * @return a {@link OpenCount}
     */
    @jakarta.annotation.Nullable
    public OpenCount getOpens() {
        return this.backingStore.get("opens");
    }
    /**
     * Gets the optOutSteps property value. Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
     * @return a {@link java.util.List<AutomationOptOutFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationOptOutFigures> getOptOutSteps() {
        return this.backingStore.get("optOutSteps");
    }
    /**
     * Gets the paths property value. Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork&apos;s Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation&apos;s whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork&apos;s place there and the path&apos;s place inthe fork: one entry per path an enrollment took, so a path none took has none
     * @return a {@link java.util.List<AutomationPathFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationPathFigures> getPaths() {
        return this.backingStore.get("paths");
    }
    /**
     * Gets the results property value. What the automation&apos;s enrollments did over the chosen period and the period before it
     * @return a {@link AutomationResults}
     */
    @jakarta.annotation.Nullable
    public AutomationResults getResults() {
        return this.backingStore.get("results");
    }
    /**
     * Gets the revenue property value. Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
     * @return a {@link MessageRevenue}
     */
    @jakarta.annotation.Nullable
    public MessageRevenue getRevenue() {
        return this.backingStore.get("revenue");
    }
    /**
     * Gets the revenuePerRecipient property value. The automation&apos;s attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getRevenuePerRecipient() {
        return this.backingStore.get("revenuePerRecipient");
    }
    /**
     * Gets the setFieldSteps property value. Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
     * @return a {@link java.util.List<AutomationSetFieldFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationSetFieldFigures> getSetFieldSteps() {
        return this.backingStore.get("setFieldSteps");
    }
    /**
     * Gets the splits property value. Each Split of the version read (the `version` query, the live one by default): its paths&apos;figures over that version&apos;s enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
     * @return a {@link java.util.List<AutomationSplitFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationSplitFigures> getSplits() {
        return this.backingStore.get("splits");
    }
    /**
     * Gets the steps property value. The send Steps&apos; messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation&apos;s messages was sent from or an active enrollment&apos;s send waits at now
     * @return a {@link java.util.List<AutomationStepFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationStepFigures> getSteps() {
        return this.backingStore.get("steps");
    }
    /**
     * Gets the unsubscribed property value. The unsubscribes recorded through the automation on each Channel, over its whole history: its`&lt;channel&gt;.unsubscribed` Events. An Erasure clears the automation from an erased Contact&apos;sEvents, so their unsubscribes no longer count here
     * @return a {@link AutomationUnsubscribed}
     */
    @jakarta.annotation.Nullable
    public AutomationUnsubscribed getUnsubscribed() {
        return this.backingStore.get("unsubscribed");
    }
    /**
     * Gets the versionSteps property value. The send Steps&apos; messages by version and Step id, in version order and, within a version, inits Step order
     * @return a {@link java.util.List<AutomationVersionStepFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationVersionStepFigures> getVersionSteps() {
        return this.backingStore.get("versionSteps");
    }
    /**
     * Gets the waitUntilSteps property value. Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
     * @return a {@link java.util.List<AutomationWaitUntilFigures>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationWaitUntilFigures> getWaitUntilSteps() {
        return this.backingStore.get("waitUntilSteps");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("bounced", this.getBounced());
        writer.writeIntegerValue("captured", this.getCaptured());
        writer.writeIntegerValue("clicks", this.getClicks());
        writer.writeIntegerValue("complained", this.getComplained());
        writer.writeIntegerValue("delivered", this.getDelivered());
        writer.writeCollectionOfObjectValues("enrollSteps", this.getEnrollSteps());
        writer.writeCollectionOfObjectValues("links", this.getLinks());
        writer.writeObjectValue("machineOpens", this.getMachineOpens());
        writer.writeCollectionOfObjectValues("notifySteps", this.getNotifySteps());
        writer.writeObjectValue("opens", this.getOpens());
        writer.writeCollectionOfObjectValues("optOutSteps", this.getOptOutSteps());
        writer.writeCollectionOfObjectValues("paths", this.getPaths());
        writer.writeObjectValue("results", this.getResults());
        writer.writeObjectValue("revenue", this.getRevenue());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
        writer.writeCollectionOfObjectValues("setFieldSteps", this.getSetFieldSteps());
        writer.writeCollectionOfObjectValues("splits", this.getSplits());
        writer.writeCollectionOfObjectValues("steps", this.getSteps());
        writer.writeObjectValue("unsubscribed", this.getUnsubscribed());
        writer.writeCollectionOfObjectValues("versionSteps", this.getVersionSteps());
        writer.writeCollectionOfObjectValues("waitUntilSteps", this.getWaitUntilSteps());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the bounced property value. Messages the provider reported bounced, read from the delivery result stamped on each message
     * @param value Value to set for the bounced property.
     */
    public void setBounced(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("bounced", value);
    }
    /**
     * Sets the captured property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the clicks property value. Clicks recorded on the automation&apos;s emails, every click counted
     * @param value Value to set for the clicks property.
     */
    public void setClicks(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("clicks", value);
    }
    /**
     * Sets the complained property value. Messages a recipient complained about, read from the delivery result stamped on each message
     * @param value Value to set for the complained property.
     */
    public void setComplained(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("complained", value);
    }
    /**
     * Sets the delivered property value. Messages the provider reported delivered, read from the delivery result stamped on each message
     * @param value Value to set for the delivered property.
     */
    public void setDelivered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("delivered", value);
    }
    /**
     * Sets the enrollSteps property value. Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
     * @param value Value to set for the enrollSteps property.
     */
    public void setEnrollSteps(@jakarta.annotation.Nullable final java.util.List<AutomationEnrollFigures> value) {
        this.backingStore.set("enrollSteps", value);
    }
    /**
     * Sets the links property value. One entry per clicked link, most clicked first
     * @param value Value to set for the links property.
     */
    public void setLinks(@jakarta.annotation.Nullable final java.util.List<LinkClicks> value) {
        this.backingStore.set("links", value);
    }
    /**
     * Sets the machineOpens property value. Machine opens recorded on the automation&apos;s emails, every open counted
     * @param value Value to set for the machineOpens property.
     */
    public void setMachineOpens(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("machineOpens", value);
    }
    /**
     * Sets the notifySteps property value. Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
     * @param value Value to set for the notifySteps property.
     */
    public void setNotifySteps(@jakarta.annotation.Nullable final java.util.List<AutomationNotifyFigures> value) {
        this.backingStore.set("notifySteps", value);
    }
    /**
     * Sets the opens property value. Human opens recorded on the automation&apos;s emails, every open counted
     * @param value Value to set for the opens property.
     */
    public void setOpens(@jakarta.annotation.Nullable final OpenCount value) {
        this.backingStore.set("opens", value);
    }
    /**
     * Sets the optOutSteps property value. Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
     * @param value Value to set for the optOutSteps property.
     */
    public void setOptOutSteps(@jakarta.annotation.Nullable final java.util.List<AutomationOptOutFigures> value) {
        this.backingStore.set("optOutSteps", value);
    }
    /**
     * Sets the paths property value. Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork&apos;s Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation&apos;s whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork&apos;s place there and the path&apos;s place inthe fork: one entry per path an enrollment took, so a path none took has none
     * @param value Value to set for the paths property.
     */
    public void setPaths(@jakarta.annotation.Nullable final java.util.List<AutomationPathFigures> value) {
        this.backingStore.set("paths", value);
    }
    /**
     * Sets the results property value. What the automation&apos;s enrollments did over the chosen period and the period before it
     * @param value Value to set for the results property.
     */
    public void setResults(@jakarta.annotation.Nullable final AutomationResults value) {
        this.backingStore.set("results", value);
    }
    /**
     * Sets the revenue property value. Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
     * @param value Value to set for the revenue property.
     */
    public void setRevenue(@jakarta.annotation.Nullable final MessageRevenue value) {
        this.backingStore.set("revenue", value);
    }
    /**
     * Sets the revenuePerRecipient property value. The automation&apos;s attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
     * @param value Value to set for the revenuePerRecipient property.
     */
    public void setRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("revenuePerRecipient", value);
    }
    /**
     * Sets the setFieldSteps property value. Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
     * @param value Value to set for the setFieldSteps property.
     */
    public void setSetFieldSteps(@jakarta.annotation.Nullable final java.util.List<AutomationSetFieldFigures> value) {
        this.backingStore.set("setFieldSteps", value);
    }
    /**
     * Sets the splits property value. Each Split of the version read (the `version` query, the live one by default): its paths&apos;figures over that version&apos;s enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
     * @param value Value to set for the splits property.
     */
    public void setSplits(@jakarta.annotation.Nullable final java.util.List<AutomationSplitFigures> value) {
        this.backingStore.set("splits", value);
    }
    /**
     * Sets the steps property value. The send Steps&apos; messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation&apos;s messages was sent from or an active enrollment&apos;s send waits at now
     * @param value Value to set for the steps property.
     */
    public void setSteps(@jakarta.annotation.Nullable final java.util.List<AutomationStepFigures> value) {
        this.backingStore.set("steps", value);
    }
    /**
     * Sets the unsubscribed property value. The unsubscribes recorded through the automation on each Channel, over its whole history: its`&lt;channel&gt;.unsubscribed` Events. An Erasure clears the automation from an erased Contact&apos;sEvents, so their unsubscribes no longer count here
     * @param value Value to set for the unsubscribed property.
     */
    public void setUnsubscribed(@jakarta.annotation.Nullable final AutomationUnsubscribed value) {
        this.backingStore.set("unsubscribed", value);
    }
    /**
     * Sets the versionSteps property value. The send Steps&apos; messages by version and Step id, in version order and, within a version, inits Step order
     * @param value Value to set for the versionSteps property.
     */
    public void setVersionSteps(@jakarta.annotation.Nullable final java.util.List<AutomationVersionStepFigures> value) {
        this.backingStore.set("versionSteps", value);
    }
    /**
     * Sets the waitUntilSteps property value. Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
     * @param value Value to set for the waitUntilSteps property.
     */
    public void setWaitUntilSteps(@jakarta.annotation.Nullable final java.util.List<AutomationWaitUntilFigures> value) {
        this.backingStore.set("waitUntilSteps", value);
    }
}
