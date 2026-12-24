<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A named authorization to use a Provider account in this Workspace.
*/
class ConnectionResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionResource {
        return new ConnectionResource();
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
     * Gets the canChangeAuthorization property value. Whether Workspace managers may replace its credentials.
     * @return bool|null
    */
    public function getCanChangeAuthorization(): ?bool {
        $val = $this->getBackingStore()->get('canChangeAuthorization');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'canChangeAuthorization'");
    }

    /**
     * Gets the canDelete property value. Whether Workspace managers may remove it when it has no uses.
     * @return bool|null
    */
    public function getCanDelete(): ?bool {
        $val = $this->getBackingStore()->get('canDelete');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'canDelete'");
    }

    /**
     * Gets the canSetPause property value. Whether Workspace managers may pause or resume it.
     * @return bool|null
    */
    public function getCanSetPause(): ?bool {
        $val = $this->getBackingStore()->get('canSetPause');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'canSetPause'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'canChangeAuthorization' => fn(ParseNode $n) => $o->setCanChangeAuthorization($n->getBooleanValue()),
            'canDelete' => fn(ParseNode $n) => $o->setCanDelete($n->getBooleanValue()),
            'canSetPause' => fn(ParseNode $n) => $o->setCanSetPause($n->getBooleanValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'managed' => fn(ParseNode $n) => $o->setManaged($n->getBooleanValue()),
            'maxPerDay' => fn(ParseNode $n) => $o->setMaxPerDay($n->getObjectValue([ConnectionResource_maxPerDay::class, 'createFromDiscriminatorValue'])),
            'maxPerSecond' => fn(ParseNode $n) => $o->setMaxPerSecond($n->getObjectValue([ConnectionResource_maxPerSecond::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'needsAttention' => fn(ParseNode $n) => $o->setNeedsAttention($n->getBooleanValue()),
            'paused' => fn(ParseNode $n) => $o->setPaused($n->getBooleanValue()),
            'providerId' => fn(ParseNode $n) => $o->setProviderId($n->getStringValue()),
            'providerLimit' => fn(ParseNode $n) => $o->setProviderLimit($n->getObjectValue([ProviderLimitStatus::class, 'createFromDiscriminatorValue'])),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'settingsVersion' => fn(ParseNode $n) => $o->setSettingsVersion($n->getIntegerValue()),
            'standing' => fn(ParseNode $n) => $o->setStanding($n->getObjectValue([ConnectionStanding::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The Connection ID.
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
     * Gets the managed property value. Whether the Instance operator provisioned this Connection.
     * @return bool|null
    */
    public function getManaged(): ?bool {
        $val = $this->getBackingStore()->get('managed');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'managed'");
    }

    /**
     * Gets the maxPerDay property value. Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
     * @return ConnectionResource_maxPerDay|null
    */
    public function getMaxPerDay(): ?ConnectionResource_maxPerDay {
        $val = $this->getBackingStore()->get('maxPerDay');
        if (is_null($val) || $val instanceof ConnectionResource_maxPerDay) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerDay'");
    }

    /**
     * Gets the maxPerSecond property value. Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
     * @return ConnectionResource_maxPerSecond|null
    */
    public function getMaxPerSecond(): ?ConnectionResource_maxPerSecond {
        $val = $this->getBackingStore()->get('maxPerSecond');
        if (is_null($val) || $val instanceof ConnectionResource_maxPerSecond) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerSecond'");
    }

    /**
     * Gets the name property value. At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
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
     * Gets the needsAttention property value. Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
     * @return bool|null
    */
    public function getNeedsAttention(): ?bool {
        $val = $this->getBackingStore()->get('needsAttention');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'needsAttention'");
    }

    /**
     * Gets the paused property value. Whether this Connection suspends every attached use.
     * @return bool|null
    */
    public function getPaused(): ?bool {
        $val = $this->getBackingStore()->get('paused');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paused'");
    }

    /**
     * Gets the providerId property value. The stable Provider identifier.
     * @return string|null
    */
    public function getProviderId(): ?string {
        $val = $this->getBackingStore()->get('providerId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerId'");
    }

    /**
     * Gets the providerLimit property value. The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
     * @return ProviderLimitStatus|null
    */
    public function getProviderLimit(): ?ProviderLimitStatus {
        $val = $this->getBackingStore()->get('providerLimit');
        if (is_null($val) || $val instanceof ProviderLimitStatus) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerLimit'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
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
     * Gets the settingsVersion property value. The version of the stored account settings.
     * @return int|null
    */
    public function getSettingsVersion(): ?int {
        $val = $this->getBackingStore()->get('settingsVersion');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'settingsVersion'");
    }

    /**
     * Gets the standing property value. What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration.
     * @return ConnectionStanding|null
    */
    public function getStanding(): ?ConnectionStanding {
        $val = $this->getBackingStore()->get('standing');
        if (is_null($val) || $val instanceof ConnectionStanding) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'standing'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('canChangeAuthorization', $this->getCanChangeAuthorization());
        $writer->writeBooleanValue('canDelete', $this->getCanDelete());
        $writer->writeBooleanValue('canSetPause', $this->getCanSetPause());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeBooleanValue('managed', $this->getManaged());
        $writer->writeObjectValue('maxPerDay', $this->getMaxPerDay());
        $writer->writeObjectValue('maxPerSecond', $this->getMaxPerSecond());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeBooleanValue('needsAttention', $this->getNeedsAttention());
        $writer->writeBooleanValue('paused', $this->getPaused());
        $writer->writeStringValue('providerId', $this->getProviderId());
        $writer->writeObjectValue('providerLimit', $this->getProviderLimit());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeIntegerValue('settingsVersion', $this->getSettingsVersion());
        $writer->writeObjectValue('standing', $this->getStanding());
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
     * Sets the canChangeAuthorization property value. Whether Workspace managers may replace its credentials.
     * @param bool|null $value Value to set for the canChangeAuthorization property.
    */
    public function setCanChangeAuthorization(?bool $value): void {
        $this->getBackingStore()->set('canChangeAuthorization', $value);
    }

    /**
     * Sets the canDelete property value. Whether Workspace managers may remove it when it has no uses.
     * @param bool|null $value Value to set for the canDelete property.
    */
    public function setCanDelete(?bool $value): void {
        $this->getBackingStore()->set('canDelete', $value);
    }

    /**
     * Sets the canSetPause property value. Whether Workspace managers may pause or resume it.
     * @param bool|null $value Value to set for the canSetPause property.
    */
    public function setCanSetPause(?bool $value): void {
        $this->getBackingStore()->set('canSetPause', $value);
    }

    /**
     * Sets the id property value. The Connection ID.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the managed property value. Whether the Instance operator provisioned this Connection.
     * @param bool|null $value Value to set for the managed property.
    */
    public function setManaged(?bool $value): void {
        $this->getBackingStore()->set('managed', $value);
    }

    /**
     * Sets the maxPerDay property value. Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
     * @param ConnectionResource_maxPerDay|null $value Value to set for the maxPerDay property.
    */
    public function setMaxPerDay(?ConnectionResource_maxPerDay $value): void {
        $this->getBackingStore()->set('maxPerDay', $value);
    }

    /**
     * Sets the maxPerSecond property value. Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
     * @param ConnectionResource_maxPerSecond|null $value Value to set for the maxPerSecond property.
    */
    public function setMaxPerSecond(?ConnectionResource_maxPerSecond $value): void {
        $this->getBackingStore()->set('maxPerSecond', $value);
    }

    /**
     * Sets the name property value. At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the needsAttention property value. Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
     * @param bool|null $value Value to set for the needsAttention property.
    */
    public function setNeedsAttention(?bool $value): void {
        $this->getBackingStore()->set('needsAttention', $value);
    }

    /**
     * Sets the paused property value. Whether this Connection suspends every attached use.
     * @param bool|null $value Value to set for the paused property.
    */
    public function setPaused(?bool $value): void {
        $this->getBackingStore()->set('paused', $value);
    }

    /**
     * Sets the providerId property value. The stable Provider identifier.
     * @param string|null $value Value to set for the providerId property.
    */
    public function setProviderId(?string $value): void {
        $this->getBackingStore()->set('providerId', $value);
    }

    /**
     * Sets the providerLimit property value. The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
     * @param ProviderLimitStatus|null $value Value to set for the providerLimit property.
    */
    public function setProviderLimit(?ProviderLimitStatus $value): void {
        $this->getBackingStore()->set('providerLimit', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the settingsVersion property value. The version of the stored account settings.
     * @param int|null $value Value to set for the settingsVersion property.
    */
    public function setSettingsVersion(?int $value): void {
        $this->getBackingStore()->set('settingsVersion', $value);
    }

    /**
     * Sets the standing property value. What the provider says about this Connection's account (ADR 0327): read once for every Integration through it, never per Integration.
     * @param ConnectionStanding|null $value Value to set for the standing property.
    */
    public function setStanding(?ConnectionStanding $value): void {
        $this->getBackingStore()->set('standing', $value);
    }

}
