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
 * The Workspace the token acts in
*/
class WorkspaceResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WorkspaceResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WorkspaceResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WorkspaceResource {
        return new WorkspaceResource();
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
     * Gets the consentStatementRequired property value. Whether a Consent statement (ADR 0268) is still required before marketing email is armed:true while the Instance asks for one, the Workspace does not require confirmed opt-in and noperson has stated, in the console's Workspace settings, that its list agreed to receive itsmarketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation withan email send step are a 409 consent_statement_required. Read-only: only a person states it.
     * @return bool|null
    */
    public function getConsentStatementRequired(): ?bool {
        $val = $this->getBackingStore()->get('consentStatementRequired');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'consentStatementRequired'");
    }

    /**
     * Gets the engagementTrackingDefault property value. The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole's Workspace settings.
     * @return EngagementTrackingDecision|null
    */
    public function getEngagementTrackingDefault(): ?EngagementTrackingDecision {
        $val = $this->getBackingStore()->get('engagementTrackingDefault');
        if (is_null($val) || $val instanceof EngagementTrackingDecision) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingDefault'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'consentStatementRequired' => fn(ParseNode $n) => $o->setConsentStatementRequired($n->getBooleanValue()),
            'engagementTrackingDefault' => fn(ParseNode $n) => $o->setEngagementTrackingDefault($n->getEnumValue(EngagementTrackingDecision::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'linkIdentityEnabled' => fn(ParseNode $n) => $o->setLinkIdentityEnabled($n->getBooleanValue()),
            'linkIdentityHosts' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setLinkIdentityHosts($val);
            },
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'postalAddress' => fn(ParseNode $n) => $o->setPostalAddress($n->getObjectValue([PostalAddress::class, 'createFromDiscriminatorValue'])),
            'requireConfirmedOptIn' => fn(ParseNode $n) => $o->setRequireConfirmedOptIn($n->getBooleanValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'sendCap' => fn(ParseNode $n) => $o->setSendCap($n->getObjectValue([SendCap::class, 'createFromDiscriminatorValue'])),
            'timezone' => fn(ParseNode $n) => $o->setTimezone($n->getStringValue()),
        ];
    }

    /**
     * Gets the id property value. The Workspace id: its short opaque public address
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the linkIdentityEnabled property value. Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient's contact. Read-only: only a person changes it, in the console's tracking settings.
     * @return bool|null
    */
    public function getLinkIdentityEnabled(): ?bool {
        $val = $this->getBackingStore()->get('linkIdentityEnabled');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'linkIdentityEnabled'");
    }

    /**
     * Gets the linkIdentityHosts property value. The hostnames of the Workspace's own sites a Link identity token may be added to a link of
     * @return array<string>|null
    */
    public function getLinkIdentityHosts(): ?array {
        $val = $this->getBackingStore()->get('linkIdentityHosts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'linkIdentityHosts'");
    }

    /**
     * Gets the name property value. Display name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the postalAddress property value. The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console's Workspace settings.
     * @return PostalAddress|null
    */
    public function getPostalAddress(): ?PostalAddress {
        $val = $this->getBackingStore()->get('postalAddress');
        if (is_null($val) || $val instanceof PostalAddress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'postalAddress'");
    }

    /**
     * Gets the requireConfirmedOptIn property value. Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace's choice. Read-only: only a person turns iton, in the console's Workspace settings, affirming that the current mailable list consented.
     * @return bool|null
    */
    public function getRequireConfirmedOptIn(): ?bool {
        $val = $this->getBackingStore()->get('requireConfirmedOptIn');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'requireConfirmedOptIn'");
    }

    /**
     * Gets the revision property value. The revision of the Workspace this answer shows (ADR 0119)
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the sendCap property value. The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
     * @return SendCap|null
    */
    public function getSendCap(): ?SendCap {
        $val = $this->getBackingStore()->get('sendCap');
        if (is_null($val) || $val instanceof SendCap) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendCap'");
    }

    /**
     * Gets the timezone property value. The IANA time zone every analytics report counts its days in (ADR 0057)
     * @return string|null
    */
    public function getTimezone(): ?string {
        $val = $this->getBackingStore()->get('timezone');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timezone'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('consentStatementRequired', $this->getConsentStatementRequired());
        $writer->writeEnumValue('engagementTrackingDefault', $this->getEngagementTrackingDefault());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeBooleanValue('linkIdentityEnabled', $this->getLinkIdentityEnabled());
        $writer->writeCollectionOfPrimitiveValues('linkIdentityHosts', $this->getLinkIdentityHosts());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeObjectValue('postalAddress', $this->getPostalAddress());
        $writer->writeBooleanValue('requireConfirmedOptIn', $this->getRequireConfirmedOptIn());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('sendCap', $this->getSendCap());
        $writer->writeStringValue('timezone', $this->getTimezone());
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
     * Sets the consentStatementRequired property value. Whether a Consent statement (ADR 0268) is still required before marketing email is armed:true while the Instance asks for one, the Workspace does not require confirmed opt-in and noperson has stated, in the console's Workspace settings, that its list agreed to receive itsmarketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation withan email send step are a 409 consent_statement_required. Read-only: only a person states it.
     * @param bool|null $value Value to set for the consentStatementRequired property.
    */
    public function setConsentStatementRequired(?bool $value): void {
        $this->getBackingStore()->set('consentStatementRequired', $value);
    }

    /**
     * Sets the engagementTrackingDefault property value. The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole's Workspace settings.
     * @param EngagementTrackingDecision|null $value Value to set for the engagementTrackingDefault property.
    */
    public function setEngagementTrackingDefault(?EngagementTrackingDecision $value): void {
        $this->getBackingStore()->set('engagementTrackingDefault', $value);
    }

    /**
     * Sets the id property value. The Workspace id: its short opaque public address
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the linkIdentityEnabled property value. Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient's contact. Read-only: only a person changes it, in the console's tracking settings.
     * @param bool|null $value Value to set for the linkIdentityEnabled property.
    */
    public function setLinkIdentityEnabled(?bool $value): void {
        $this->getBackingStore()->set('linkIdentityEnabled', $value);
    }

    /**
     * Sets the linkIdentityHosts property value. The hostnames of the Workspace's own sites a Link identity token may be added to a link of
     * @param array<string>|null $value Value to set for the linkIdentityHosts property.
    */
    public function setLinkIdentityHosts(?array $value): void {
        $this->getBackingStore()->set('linkIdentityHosts', $value);
    }

    /**
     * Sets the name property value. Display name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the postalAddress property value. The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console's Workspace settings.
     * @param PostalAddress|null $value Value to set for the postalAddress property.
    */
    public function setPostalAddress(?PostalAddress $value): void {
        $this->getBackingStore()->set('postalAddress', $value);
    }

    /**
     * Sets the requireConfirmedOptIn property value. Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace's choice. Read-only: only a person turns iton, in the console's Workspace settings, affirming that the current mailable list consented.
     * @param bool|null $value Value to set for the requireConfirmedOptIn property.
    */
    public function setRequireConfirmedOptIn(?bool $value): void {
        $this->getBackingStore()->set('requireConfirmedOptIn', $value);
    }

    /**
     * Sets the revision property value. The revision of the Workspace this answer shows (ADR 0119)
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the sendCap property value. The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
     * @param SendCap|null $value Value to set for the sendCap property.
    */
    public function setSendCap(?SendCap $value): void {
        $this->getBackingStore()->set('sendCap', $value);
    }

    /**
     * Sets the timezone property value. The IANA time zone every analytics report counts its days in (ADR 0057)
     * @param string|null $value Value to set for the timezone property.
    */
    public function setTimezone(?string $value): void {
        $this->getBackingStore()->set('timezone', $value);
    }

}
