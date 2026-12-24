<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * What the provider says about a Connection's account (ADR 0327). A stopped account or refused credentials hold every Integration through the Connection; the rest are warnings. A save of new credentials clears all of it.
*/
class ConnectionStanding implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionStanding and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionStanding
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionStanding {
        return new ConnectionStanding();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the enforcement property value. What the provider last said it is doing about the account's sending; null is nothing.
     * @return ProviderEnforcement|null
    */
    public function getEnforcement(): ?ProviderEnforcement {
        $val = $this->getBackingStore()->get('enforcement');
        if (is_null($val) || $val instanceof ProviderEnforcement) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enforcement'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'enforcement' => fn(ParseNode $n) => $o->setEnforcement($n->getEnumValue(ProviderEnforcement::class)),
            'hold' => fn(ParseNode $n) => $o->setHold($n->getEnumValue(HoldReason::class)),
            'quotaCheckedAt' => fn(ParseNode $n) => $o->setQuotaCheckedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'quotaNotReported' => fn(ParseNode $n) => $o->setQuotaNotReported($n->getBooleanValue()),
            'quotaUnavailableSince' => fn(ParseNode $n) => $o->setQuotaUnavailableSince($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'refusedAt' => fn(ParseNode $n) => $o->setRefusedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'reportedMaxPerDay' => fn(ParseNode $n) => $o->setReportedMaxPerDay($n->getObjectValue([ConnectionStanding_reportedMaxPerDay::class, 'createFromDiscriminatorValue'])),
            'reportedMaxPerSecond' => fn(ParseNode $n) => $o->setReportedMaxPerSecond($n->getObjectValue([ConnectionStanding_reportedMaxPerSecond::class, 'createFromDiscriminatorValue'])),
            'sandbox' => fn(ParseNode $n) => $o->setSandbox($n->getBooleanValue()),
            'settingsFault' => fn(ParseNode $n) => $o->setSettingsFault($n->getEnumValue(ConnectionSettingsFault::class)),
            'settingsStoppedAt' => fn(ParseNode $n) => $o->setSettingsStoppedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'warnings' => fn(ParseNode $n) => $o->setWarnings($n->getCollectionOfEnumValues(ConnectionStandingWarning::class)),
        ];
    }

    /**
     * Gets the hold property value. Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
     * @return HoldReason|null
    */
    public function getHold(): ?HoldReason {
        $val = $this->getBackingStore()->get('hold');
        if (is_null($val) || $val instanceof HoldReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hold'");
    }

    /**
     * Gets the quotaCheckedAt property value. When the quota was last read, successfully or not; null before the first read.
     * @return Timestamp|null
    */
    public function getQuotaCheckedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('quotaCheckedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'quotaCheckedAt'");
    }

    /**
     * Gets the quotaNotReported property value. Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
     * @return bool|null
    */
    public function getQuotaNotReported(): ?bool {
        $val = $this->getBackingStore()->get('quotaNotReported');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'quotaNotReported'");
    }

    /**
     * Gets the quotaUnavailableSince property value. When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
     * @return Timestamp|null
    */
    public function getQuotaUnavailableSince(): ?Timestamp {
        $val = $this->getBackingStore()->get('quotaUnavailableSince');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'quotaUnavailableSince'");
    }

    /**
     * Gets the refusedAt property value. When a send found the provider refusing the Connection's credentials; null while none has.
     * @return Timestamp|null
    */
    public function getRefusedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('refusedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'refusedAt'");
    }

    /**
     * Gets the reportedMaxPerDay property value. The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
     * @return ConnectionStanding_reportedMaxPerDay|null
    */
    public function getReportedMaxPerDay(): ?ConnectionStanding_reportedMaxPerDay {
        $val = $this->getBackingStore()->get('reportedMaxPerDay');
        if (is_null($val) || $val instanceof ConnectionStanding_reportedMaxPerDay) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reportedMaxPerDay'");
    }

    /**
     * Gets the reportedMaxPerSecond property value. The most messages per second the provider reports the account allows; null when it reports none.
     * @return ConnectionStanding_reportedMaxPerSecond|null
    */
    public function getReportedMaxPerSecond(): ?ConnectionStanding_reportedMaxPerSecond {
        $val = $this->getBackingStore()->get('reportedMaxPerSecond');
        if (is_null($val) || $val instanceof ConnectionStanding_reportedMaxPerSecond) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reportedMaxPerSecond'");
    }

    /**
     * Gets the sandbox property value. Whether the provider last said the account is in its sandbox.
     * @return bool|null
    */
    public function getSandbox(): ?bool {
        $val = $this->getBackingStore()->get('sandbox');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sandbox'");
    }

    /**
     * Gets the settingsFault property value. Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
     * @return ConnectionSettingsFault|null
    */
    public function getSettingsFault(): ?ConnectionSettingsFault {
        $val = $this->getBackingStore()->get('settingsFault');
        if (is_null($val) || $val instanceof ConnectionSettingsFault) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'settingsFault'");
    }

    /**
     * Gets the settingsStoppedAt property value. Since when the app cannot use the stored settings; null while it can.
     * @return Timestamp|null
    */
    public function getSettingsStoppedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('settingsStoppedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'settingsStoppedAt'");
    }

    /**
     * Gets the warnings property value. What is worth flagging about the account; empty when nothing is.
     * @return array<ConnectionStandingWarning>|null
    */
    public function getWarnings(): ?array {
        $val = $this->getBackingStore()->get('warnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConnectionStandingWarning::class);
            /** @var array<ConnectionStandingWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'warnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('enforcement', $this->getEnforcement());
        $writer->writeEnumValue('hold', $this->getHold());
        $writer->writeObjectValue('quotaCheckedAt', $this->getQuotaCheckedAt());
        $writer->writeBooleanValue('quotaNotReported', $this->getQuotaNotReported());
        $writer->writeObjectValue('quotaUnavailableSince', $this->getQuotaUnavailableSince());
        $writer->writeObjectValue('refusedAt', $this->getRefusedAt());
        $writer->writeObjectValue('reportedMaxPerDay', $this->getReportedMaxPerDay());
        $writer->writeObjectValue('reportedMaxPerSecond', $this->getReportedMaxPerSecond());
        $writer->writeBooleanValue('sandbox', $this->getSandbox());
        $writer->writeEnumValue('settingsFault', $this->getSettingsFault());
        $writer->writeObjectValue('settingsStoppedAt', $this->getSettingsStoppedAt());
        $writer->writeCollectionOfEnumValues('warnings', $this->getWarnings());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the enforcement property value. What the provider last said it is doing about the account's sending; null is nothing.
     * @param ProviderEnforcement|null $value Value to set for the enforcement property.
    */
    public function setEnforcement(?ProviderEnforcement $value): void {
        $this->getBackingStore()->set('enforcement', $value);
    }

    /**
     * Sets the hold property value. Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
     * @param HoldReason|null $value Value to set for the hold property.
    */
    public function setHold(?HoldReason $value): void {
        $this->getBackingStore()->set('hold', $value);
    }

    /**
     * Sets the quotaCheckedAt property value. When the quota was last read, successfully or not; null before the first read.
     * @param Timestamp|null $value Value to set for the quotaCheckedAt property.
    */
    public function setQuotaCheckedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('quotaCheckedAt', $value);
    }

    /**
     * Sets the quotaNotReported property value. Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
     * @param bool|null $value Value to set for the quotaNotReported property.
    */
    public function setQuotaNotReported(?bool $value): void {
        $this->getBackingStore()->set('quotaNotReported', $value);
    }

    /**
     * Sets the quotaUnavailableSince property value. When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
     * @param Timestamp|null $value Value to set for the quotaUnavailableSince property.
    */
    public function setQuotaUnavailableSince(?Timestamp $value): void {
        $this->getBackingStore()->set('quotaUnavailableSince', $value);
    }

    /**
     * Sets the refusedAt property value. When a send found the provider refusing the Connection's credentials; null while none has.
     * @param Timestamp|null $value Value to set for the refusedAt property.
    */
    public function setRefusedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('refusedAt', $value);
    }

    /**
     * Sets the reportedMaxPerDay property value. The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
     * @param ConnectionStanding_reportedMaxPerDay|null $value Value to set for the reportedMaxPerDay property.
    */
    public function setReportedMaxPerDay(?ConnectionStanding_reportedMaxPerDay $value): void {
        $this->getBackingStore()->set('reportedMaxPerDay', $value);
    }

    /**
     * Sets the reportedMaxPerSecond property value. The most messages per second the provider reports the account allows; null when it reports none.
     * @param ConnectionStanding_reportedMaxPerSecond|null $value Value to set for the reportedMaxPerSecond property.
    */
    public function setReportedMaxPerSecond(?ConnectionStanding_reportedMaxPerSecond $value): void {
        $this->getBackingStore()->set('reportedMaxPerSecond', $value);
    }

    /**
     * Sets the sandbox property value. Whether the provider last said the account is in its sandbox.
     * @param bool|null $value Value to set for the sandbox property.
    */
    public function setSandbox(?bool $value): void {
        $this->getBackingStore()->set('sandbox', $value);
    }

    /**
     * Sets the settingsFault property value. Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
     * @param ConnectionSettingsFault|null $value Value to set for the settingsFault property.
    */
    public function setSettingsFault(?ConnectionSettingsFault $value): void {
        $this->getBackingStore()->set('settingsFault', $value);
    }

    /**
     * Sets the settingsStoppedAt property value. Since when the app cannot use the stored settings; null while it can.
     * @param Timestamp|null $value Value to set for the settingsStoppedAt property.
    */
    public function setSettingsStoppedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('settingsStoppedAt', $value);
    }

    /**
     * Sets the warnings property value. What is worth flagging about the account; empty when nothing is.
     * @param array<ConnectionStandingWarning>|null $value Value to set for the warnings property.
    */
    public function setWarnings(?array $value): void {
        $this->getBackingStore()->set('warnings', $value);
    }

}
