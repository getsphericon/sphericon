package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * What the provider says about a Connection&apos;s account (ADR 0327). A stopped account or refused credentials hold every Integration through the Connection; the rest are warnings. A save of new credentials clears all of it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionStanding implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionStanding} and sets the default values.
     */
    public ConnectionStanding() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionStanding}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionStanding createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionStanding();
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
     * Gets the enforcement property value. What the provider last said it is doing about the account&apos;s sending; null is nothing.
     * @return a {@link ProviderEnforcement}
     */
    @jakarta.annotation.Nullable
    public ProviderEnforcement getEnforcement() {
        return this.backingStore.get("enforcement");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("enforcement", (n) -> { this.setEnforcement(n.getEnumValue(ProviderEnforcement::forValue)); });
        deserializerMap.put("hold", (n) -> { this.setHold(n.getEnumValue(HoldReason::forValue)); });
        deserializerMap.put("quotaCheckedAt", (n) -> { this.setQuotaCheckedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("quotaNotReported", (n) -> { this.setQuotaNotReported(n.getBooleanValue()); });
        deserializerMap.put("quotaUnavailableSince", (n) -> { this.setQuotaUnavailableSince(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("refusedAt", (n) -> { this.setRefusedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("reportedMaxPerDay", (n) -> { this.setReportedMaxPerDay(n.getObjectValue(ConnectionStandingReportedMaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("reportedMaxPerSecond", (n) -> { this.setReportedMaxPerSecond(n.getObjectValue(ConnectionStandingReportedMaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("sandbox", (n) -> { this.setSandbox(n.getBooleanValue()); });
        deserializerMap.put("settingsFault", (n) -> { this.setSettingsFault(n.getEnumValue(ConnectionSettingsFault::forValue)); });
        deserializerMap.put("settingsStoppedAt", (n) -> { this.setSettingsStoppedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfEnumValues(ConnectionStandingWarning::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hold property value. Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
     * @return a {@link HoldReason}
     */
    @jakarta.annotation.Nullable
    public HoldReason getHold() {
        return this.backingStore.get("hold");
    }
    /**
     * Gets the quotaCheckedAt property value. When the quota was last read, successfully or not; null before the first read.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getQuotaCheckedAt() {
        return this.backingStore.get("quotaCheckedAt");
    }
    /**
     * Gets the quotaNotReported property value. Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getQuotaNotReported() {
        return this.backingStore.get("quotaNotReported");
    }
    /**
     * Gets the quotaUnavailableSince property value. When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getQuotaUnavailableSince() {
        return this.backingStore.get("quotaUnavailableSince");
    }
    /**
     * Gets the refusedAt property value. When a send found the provider refusing the Connection&apos;s credentials; null while none has.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getRefusedAt() {
        return this.backingStore.get("refusedAt");
    }
    /**
     * Gets the reportedMaxPerDay property value. The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
     * @return a {@link ConnectionStandingReportedMaxPerDay}
     */
    @jakarta.annotation.Nullable
    public ConnectionStandingReportedMaxPerDay getReportedMaxPerDay() {
        return this.backingStore.get("reportedMaxPerDay");
    }
    /**
     * Gets the reportedMaxPerSecond property value. The most messages per second the provider reports the account allows; null when it reports none.
     * @return a {@link ConnectionStandingReportedMaxPerSecond}
     */
    @jakarta.annotation.Nullable
    public ConnectionStandingReportedMaxPerSecond getReportedMaxPerSecond() {
        return this.backingStore.get("reportedMaxPerSecond");
    }
    /**
     * Gets the sandbox property value. Whether the provider last said the account is in its sandbox.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getSandbox() {
        return this.backingStore.get("sandbox");
    }
    /**
     * Gets the settingsFault property value. Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
     * @return a {@link ConnectionSettingsFault}
     */
    @jakarta.annotation.Nullable
    public ConnectionSettingsFault getSettingsFault() {
        return this.backingStore.get("settingsFault");
    }
    /**
     * Gets the settingsStoppedAt property value. Since when the app cannot use the stored settings; null while it can.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSettingsStoppedAt() {
        return this.backingStore.get("settingsStoppedAt");
    }
    /**
     * Gets the warnings property value. What is worth flagging about the account; empty when nothing is.
     * @return a {@link java.util.List<ConnectionStandingWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConnectionStandingWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("enforcement", this.getEnforcement());
        writer.writeEnumValue("hold", this.getHold());
        writer.writeObjectValue("quotaCheckedAt", this.getQuotaCheckedAt());
        writer.writeBooleanValue("quotaNotReported", this.getQuotaNotReported());
        writer.writeObjectValue("quotaUnavailableSince", this.getQuotaUnavailableSince());
        writer.writeObjectValue("refusedAt", this.getRefusedAt());
        writer.writeObjectValue("reportedMaxPerDay", this.getReportedMaxPerDay());
        writer.writeObjectValue("reportedMaxPerSecond", this.getReportedMaxPerSecond());
        writer.writeBooleanValue("sandbox", this.getSandbox());
        writer.writeEnumValue("settingsFault", this.getSettingsFault());
        writer.writeObjectValue("settingsStoppedAt", this.getSettingsStoppedAt());
        writer.writeCollectionOfEnumValues("warnings", this.getWarnings());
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
     * Sets the enforcement property value. What the provider last said it is doing about the account&apos;s sending; null is nothing.
     * @param value Value to set for the enforcement property.
     */
    public void setEnforcement(@jakarta.annotation.Nullable final ProviderEnforcement value) {
        this.backingStore.set("enforcement", value);
    }
    /**
     * Sets the hold property value. Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
     * @param value Value to set for the hold property.
     */
    public void setHold(@jakarta.annotation.Nullable final HoldReason value) {
        this.backingStore.set("hold", value);
    }
    /**
     * Sets the quotaCheckedAt property value. When the quota was last read, successfully or not; null before the first read.
     * @param value Value to set for the quotaCheckedAt property.
     */
    public void setQuotaCheckedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("quotaCheckedAt", value);
    }
    /**
     * Sets the quotaNotReported property value. Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
     * @param value Value to set for the quotaNotReported property.
     */
    public void setQuotaNotReported(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("quotaNotReported", value);
    }
    /**
     * Sets the quotaUnavailableSince property value. When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
     * @param value Value to set for the quotaUnavailableSince property.
     */
    public void setQuotaUnavailableSince(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("quotaUnavailableSince", value);
    }
    /**
     * Sets the refusedAt property value. When a send found the provider refusing the Connection&apos;s credentials; null while none has.
     * @param value Value to set for the refusedAt property.
     */
    public void setRefusedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("refusedAt", value);
    }
    /**
     * Sets the reportedMaxPerDay property value. The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
     * @param value Value to set for the reportedMaxPerDay property.
     */
    public void setReportedMaxPerDay(@jakarta.annotation.Nullable final ConnectionStandingReportedMaxPerDay value) {
        this.backingStore.set("reportedMaxPerDay", value);
    }
    /**
     * Sets the reportedMaxPerSecond property value. The most messages per second the provider reports the account allows; null when it reports none.
     * @param value Value to set for the reportedMaxPerSecond property.
     */
    public void setReportedMaxPerSecond(@jakarta.annotation.Nullable final ConnectionStandingReportedMaxPerSecond value) {
        this.backingStore.set("reportedMaxPerSecond", value);
    }
    /**
     * Sets the sandbox property value. Whether the provider last said the account is in its sandbox.
     * @param value Value to set for the sandbox property.
     */
    public void setSandbox(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("sandbox", value);
    }
    /**
     * Sets the settingsFault property value. Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
     * @param value Value to set for the settingsFault property.
     */
    public void setSettingsFault(@jakarta.annotation.Nullable final ConnectionSettingsFault value) {
        this.backingStore.set("settingsFault", value);
    }
    /**
     * Sets the settingsStoppedAt property value. Since when the app cannot use the stored settings; null while it can.
     * @param value Value to set for the settingsStoppedAt property.
     */
    public void setSettingsStoppedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("settingsStoppedAt", value);
    }
    /**
     * Sets the warnings property value. What is worth flagging about the account; empty when nothing is.
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<ConnectionStandingWarning> value) {
        this.backingStore.set("warnings", value);
    }
    /**
     * Composed type wrapper for classes {@link ConnectionStandingReportedMaxPerDayMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConnectionStandingReportedMaxPerDay implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConnectionStandingReportedMaxPerDay} and sets the default values.
         */
        public ConnectionStandingReportedMaxPerDay() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConnectionStandingReportedMaxPerDay}
         */
        @jakarta.annotation.Nonnull
        public static ConnectionStandingReportedMaxPerDay createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConnectionStandingReportedMaxPerDay result = new ConnectionStandingReportedMaxPerDay();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setConnectionStandingReportedMaxPerDayMember1(new ConnectionStandingReportedMaxPerDayMember1());
            }
            return result;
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
         * Gets the ConnectionStanding_reportedMaxPerDayMember1 property value. Composed type representation for type {@link ConnectionStandingReportedMaxPerDayMember1}
         * @return a {@link ConnectionStandingReportedMaxPerDayMember1}
         */
        @jakarta.annotation.Nullable
        public ConnectionStandingReportedMaxPerDayMember1 getConnectionStandingReportedMaxPerDayMember1() {
            return this.backingStore.get("connectionStandingReportedMaxPerDayMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConnectionStandingReportedMaxPerDayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConnectionStandingReportedMaxPerDayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getConnectionStandingReportedMaxPerDayMember1());
            }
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
         * Sets the ConnectionStanding_reportedMaxPerDayMember1 property value. Composed type representation for type {@link ConnectionStandingReportedMaxPerDayMember1}
         * @param value Value to set for the ConnectionStanding_reportedMaxPerDayMember1 property.
         */
        public void setConnectionStandingReportedMaxPerDayMember1(@jakarta.annotation.Nullable final ConnectionStandingReportedMaxPerDayMember1 value) {
            this.backingStore.set("connectionStandingReportedMaxPerDayMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ConnectionStandingReportedMaxPerSecondMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConnectionStandingReportedMaxPerSecond implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConnectionStandingReportedMaxPerSecond} and sets the default values.
         */
        public ConnectionStandingReportedMaxPerSecond() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConnectionStandingReportedMaxPerSecond}
         */
        @jakarta.annotation.Nonnull
        public static ConnectionStandingReportedMaxPerSecond createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConnectionStandingReportedMaxPerSecond result = new ConnectionStandingReportedMaxPerSecond();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setConnectionStandingReportedMaxPerSecondMember1(new ConnectionStandingReportedMaxPerSecondMember1());
            }
            return result;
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
         * Gets the ConnectionStanding_reportedMaxPerSecondMember1 property value. Composed type representation for type {@link ConnectionStandingReportedMaxPerSecondMember1}
         * @return a {@link ConnectionStandingReportedMaxPerSecondMember1}
         */
        @jakarta.annotation.Nullable
        public ConnectionStandingReportedMaxPerSecondMember1 getConnectionStandingReportedMaxPerSecondMember1() {
            return this.backingStore.get("connectionStandingReportedMaxPerSecondMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConnectionStandingReportedMaxPerSecondMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConnectionStandingReportedMaxPerSecondMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getConnectionStandingReportedMaxPerSecondMember1());
            }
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
         * Sets the ConnectionStanding_reportedMaxPerSecondMember1 property value. Composed type representation for type {@link ConnectionStandingReportedMaxPerSecondMember1}
         * @param value Value to set for the ConnectionStanding_reportedMaxPerSecondMember1 property.
         */
        public void setConnectionStandingReportedMaxPerSecondMember1(@jakarta.annotation.Nullable final ConnectionStandingReportedMaxPerSecondMember1 value) {
            this.backingStore.set("connectionStandingReportedMaxPerSecondMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
}
