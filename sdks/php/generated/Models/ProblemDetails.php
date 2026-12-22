<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\ApiException;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * RFC 9457 Problem Details
*/
class ProblemDetails extends ApiException implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ProblemDetails and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ProblemDetails
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ProblemDetails {
        return new ProblemDetails();
    }

    /**
     * Gets the code property value. Why the request was refused: one value of the error catalog, on every problem
     * @return ProblemCode|null
    */
    public function escapedGetCode(): ?ProblemCode {
        $val = $this->getBackingStore()->get('code');
        if (is_null($val) || $val instanceof ProblemCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'code'");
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
     * Gets the debug property value. Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
     * @return ProblemDebug|null
    */
    public function getDebug(): ?ProblemDebug {
        $val = $this->getBackingStore()->get('debug');
        if (is_null($val) || $val instanceof ProblemDebug) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'debug'");
    }

    /**
     * Gets the detail property value. A human-readable explanation specific to this occurrence
     * @return string|null
    */
    public function getDetail(): ?string {
        $val = $this->getBackingStore()->get('detail');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'detail'");
    }

    /**
     * Gets the errors property value. Each field of the request body the problem is about, with why; empty or absent when the problem is about no field
     * @return array<FieldProblem>|null
    */
    public function getErrors(): ?array {
        $val = $this->getBackingStore()->get('errors');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, FieldProblem::class);
            /** @var array<FieldProblem>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'errors'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'code' => fn(ParseNode $n) => $o->setCode($n->getEnumValue(ProblemCode::class)),
            'debug' => fn(ParseNode $n) => $o->setDebug($n->getObjectValue([ProblemDebug::class, 'createFromDiscriminatorValue'])),
            'detail' => fn(ParseNode $n) => $o->setDetail($n->getStringValue()),
            'errors' => fn(ParseNode $n) => $o->setErrors($n->getCollectionOfObjectValues([FieldProblem::class, 'createFromDiscriminatorValue'])),
            'instance' => fn(ParseNode $n) => $o->setInstance($n->getStringValue()),
            'keyRotation' => fn(ParseNode $n) => $o->setKeyRotation($n->getObjectValue([KeyRotationRefusal::class, 'createFromDiscriminatorValue'])),
            'nextRequestAt' => fn(ParseNode $n) => $o->setNextRequestAt($n->getDateTimeValue()),
            'retryAfter' => fn(ParseNode $n) => $o->setRetryAfter($n->getIntegerValue()),
            'servedVersions' => fn(ParseNode $n) => $o->setServedVersions($n->getCollectionOfEnumValues(ApiVersion::class)),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getIntegerValue()),
            'title' => fn(ParseNode $n) => $o->setTitle($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getStringValue()),
            'usedBy' => fn(ParseNode $n) => $o->setUsedBy($n->getCollectionOfObjectValues([UsedBy::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getStringValue()),
            'workspaces' => fn(ParseNode $n) => $o->setWorkspaces($n->getCollectionOfObjectValues([SoleOwnedWorkspace::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the instance property value. A URI reference that identifies the specific occurrence
     * @return string|null
    */
    public function getInstance(): ?string {
        $val = $this->getBackingStore()->get('instance');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'instance'");
    }

    /**
     * Gets the keyRotation property value. The Key rotation whose overlap refused a new one (a 409, ADR 0344): when it started and until when its previous key is accepted
     * @return KeyRotationRefusal|null
    */
    public function getKeyRotation(): ?KeyRotationRefusal {
        $val = $this->getBackingStore()->get('keyRotation');
        if (is_null($val) || $val instanceof KeyRotationRefusal) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'keyRotation'");
    }

    /**
     * Gets the nextRequestAt property value. When the next request of the kind a 429 refused will be accepted; sent only by the Sign-upaddress wait of a verification mail request (ADR 0223)
     * @return DateTime|null
    */
    public function getNextRequestAt(): ?DateTime {
        $val = $this->getBackingStore()->get('nextRequestAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'nextRequestAt'");
    }

    /**
     * The primary error message.
     * @return string
    */
    public function getPrimaryErrorMessage(): string {
        return parent::getMessage();
    }

    /**
     * Gets the retryAfter property value. Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
     * @return int|null
    */
    public function getRetryAfter(): ?int {
        $val = $this->getBackingStore()->get('retryAfter');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'retryAfter'");
    }

    /**
     * Gets the servedVersions property value. The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`(ADR 0222): what the client can name in `Sphericon-Version` instead
     * @return array<ApiVersion>|null
    */
    public function getServedVersions(): ?array {
        $val = $this->getBackingStore()->get('servedVersions');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ApiVersion::class);
            /** @var array<ApiVersion>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'servedVersions'");
    }

    /**
     * Gets the status property value. HTTP status code
     * @return int|null
    */
    public function getStatus(): ?int {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Gets the title property value. A short, human-readable summary of the problem type
     * @return string|null
    */
    public function getTitle(): ?string {
        $val = $this->getBackingStore()->get('title');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'title'");
    }

    /**
     * Gets the type property value. A URI reference that identifies the problem type
     * @return string|null
    */
    public function getType(): ?string {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the usedBy property value. A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
     * @return array<UsedBy>|null
    */
    public function getUsedBy(): ?array {
        $val = $this->getBackingStore()->get('usedBy');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, UsedBy::class);
            /** @var array<UsedBy>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'usedBy'");
    }

    /**
     * Gets the via property value. How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts
     * @return string|null
    */
    public function getVia(): ?string {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'via'");
    }

    /**
     * Gets the workspaces property value. A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule's
     * @return array<SoleOwnedWorkspace>|null
    */
    public function getWorkspaces(): ?array {
        $val = $this->getBackingStore()->get('workspaces');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SoleOwnedWorkspace::class);
            /** @var array<SoleOwnedWorkspace>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'workspaces'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('code', $this->escapedGetCode());
        $writer->writeObjectValue('debug', $this->getDebug());
        $writer->writeStringValue('detail', $this->getDetail());
        $writer->writeCollectionOfObjectValues('errors', $this->getErrors());
        $writer->writeStringValue('instance', $this->getInstance());
        $writer->writeObjectValue('keyRotation', $this->getKeyRotation());
        $writer->writeDateTimeValue('nextRequestAt', $this->getNextRequestAt());
        $writer->writeIntegerValue('retryAfter', $this->getRetryAfter());
        $writer->writeCollectionOfEnumValues('servedVersions', $this->getServedVersions());
        $writer->writeIntegerValue('status', $this->getStatus());
        $writer->writeStringValue('title', $this->getTitle());
        $writer->writeStringValue('type', $this->getType());
        $writer->writeCollectionOfObjectValues('usedBy', $this->getUsedBy());
        $writer->writeStringValue('via', $this->getVia());
        $writer->writeCollectionOfObjectValues('workspaces', $this->getWorkspaces());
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
     * Sets the code property value. Why the request was refused: one value of the error catalog, on every problem
     * @param ProblemCode|null $value Value to set for the code property.
    */
    public function setCode(?ProblemCode $value): void {
        $this->getBackingStore()->set('code', $value);
    }

    /**
     * Sets the debug property value. Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
     * @param ProblemDebug|null $value Value to set for the debug property.
    */
    public function setDebug(?ProblemDebug $value): void {
        $this->getBackingStore()->set('debug', $value);
    }

    /**
     * Sets the detail property value. A human-readable explanation specific to this occurrence
     * @param string|null $value Value to set for the detail property.
    */
    public function setDetail(?string $value): void {
        $this->getBackingStore()->set('detail', $value);
    }

    /**
     * Sets the errors property value. Each field of the request body the problem is about, with why; empty or absent when the problem is about no field
     * @param array<FieldProblem>|null $value Value to set for the errors property.
    */
    public function setErrors(?array $value): void {
        $this->getBackingStore()->set('errors', $value);
    }

    /**
     * Sets the instance property value. A URI reference that identifies the specific occurrence
     * @param string|null $value Value to set for the instance property.
    */
    public function setInstance(?string $value): void {
        $this->getBackingStore()->set('instance', $value);
    }

    /**
     * Sets the keyRotation property value. The Key rotation whose overlap refused a new one (a 409, ADR 0344): when it started and until when its previous key is accepted
     * @param KeyRotationRefusal|null $value Value to set for the keyRotation property.
    */
    public function setKeyRotation(?KeyRotationRefusal $value): void {
        $this->getBackingStore()->set('keyRotation', $value);
    }

    /**
     * Sets the nextRequestAt property value. When the next request of the kind a 429 refused will be accepted; sent only by the Sign-upaddress wait of a verification mail request (ADR 0223)
     * @param DateTime|null $value Value to set for the nextRequestAt property.
    */
    public function setNextRequestAt(?DateTime $value): void {
        $this->getBackingStore()->set('nextRequestAt', $value);
    }

    /**
     * Sets the retryAfter property value. Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
     * @param int|null $value Value to set for the retryAfter property.
    */
    public function setRetryAfter(?int $value): void {
        $this->getBackingStore()->set('retryAfter', $value);
    }

    /**
     * Sets the servedVersions property value. The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`(ADR 0222): what the client can name in `Sphericon-Version` instead
     * @param array<ApiVersion>|null $value Value to set for the servedVersions property.
    */
    public function setServedVersions(?array $value): void {
        $this->getBackingStore()->set('servedVersions', $value);
    }

    /**
     * Sets the status property value. HTTP status code
     * @param int|null $value Value to set for the status property.
    */
    public function setStatus(?int $value): void {
        $this->getBackingStore()->set('status', $value);
    }

    /**
     * Sets the title property value. A short, human-readable summary of the problem type
     * @param string|null $value Value to set for the title property.
    */
    public function setTitle(?string $value): void {
        $this->getBackingStore()->set('title', $value);
    }

    /**
     * Sets the type property value. A URI reference that identifies the problem type
     * @param string|null $value Value to set for the type property.
    */
    public function setType(?string $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the usedBy property value. A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
     * @param array<UsedBy>|null $value Value to set for the usedBy property.
    */
    public function setUsedBy(?array $value): void {
        $this->getBackingStore()->set('usedBy', $value);
    }

    /**
     * Sets the via property value. How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts
     * @param string|null $value Value to set for the via property.
    */
    public function setVia(?string $value): void {
        $this->getBackingStore()->set('via', $value);
    }

    /**
     * Sets the workspaces property value. A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule's
     * @param array<SoleOwnedWorkspace>|null $value Value to set for the workspaces property.
    */
    public function setWorkspaces(?array $value): void {
        $this->getBackingStore()->set('workspaces', $value);
    }

}
